package server

import (
	"archive/zip"
	"bytes"
	"embed"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"localshare/internal/share"
)

//go:embed testdata
var testFS embed.FS

func newTestServer(t *testing.T, auth, upload bool) (*Server, *share.TokenStore, string) {
	t.Helper()
	root := t.TempDir()
	store := share.NewFileStore(root)
	tokens := share.NewTokenStore()
	srv, err := New(store, tokens, testFS, "testdata", auth, upload)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := srv.Start(0); err != nil {
		t.Fatalf("Start: %v", err)
	}
	t.Cleanup(func() { _ = srv.Stop() })
	// 等待监听就绪
	deadline := time.Now().Add(2 * time.Second)
	for srv.Addr() == "" && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	return srv, tokens, root
}

func TestAuthGate(t *testing.T) {
	srv, tokens, _ := newTestServer(t, true, false)
	base := "http://" + srv.Addr()

	// 无令牌 → 401
	resp, err := http.Get(base + "/api/list?path=")
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("无令牌应 401, 得到 %d", resp.StatusCode)
	}
	resp.Body.Close()

	// 错误令牌 → 401
	resp, _ = http.Get(base + "/api/list?access=wrong")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("错误令牌应 401, 得到 %d", resp.StatusCode)
	}
	resp.Body.Close()

	// 正确令牌 → 200
	resp, err = http.Get(base + "/api/list?access=" + tokens.Get())
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("正确令牌应 200, 得到 %d", resp.StatusCode)
	}
	resp.Body.Close()

	// 关闭鉴权后无令牌也可访问
	srv.SetAuthEnabled(false)
	resp, _ = http.Get(base + "/api/list")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("关闭鉴权后应 200, 得到 %d", resp.StatusCode)
	}
	resp.Body.Close()
}

func TestListAndTraversal(t *testing.T) {
	srv, _, root := newTestServer(t, false, false)
	if err := os.MkdirAll(filepath.Join(root, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "sub", "b.txt"), []byte("world"), 0o644); err != nil {
		t.Fatal(err)
	}
	base := "http://" + srv.Addr()

	// 列表：文件夹优先
	resp, err := http.Get(base + "/api/list?path=")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	s := string(body)
	if !strings.Contains(s, "a.txt") || !strings.Contains(s, "sub") {
		t.Fatalf("列表缺少条目: %s", s)
	}
	if strings.Index(s, "sub") > strings.Index(s, "a.txt") {
		t.Fatal("文件夹应排在文件前面")
	}

	// 路径穿越被拒
	resp, _ = http.Get(base + "/api/list?path=../../../../etc")
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("穿越路径应 400, 得到 %d", resp.StatusCode)
	}
	resp.Body.Close()
}

func TestFileAndZipDownload(t *testing.T) {
	srv, _, root := newTestServer(t, false, false)
	_ = os.WriteFile(filepath.Join(root, "f.txt"), []byte("data"), 0o644)
	_ = os.MkdirAll(filepath.Join(root, "dir"), 0o755)
	_ = os.WriteFile(filepath.Join(root, "dir", "g.txt"), []byte("zipme"), 0o644)
	base := "http://" + srv.Addr()

	// 文件下载
	resp, err := http.Get(base + "/download?path=f.txt")
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("文件下载应 200, 得到 %d", resp.StatusCode)
	}
	if cd := resp.Header.Get("Content-Disposition"); !strings.Contains(cd, "attachment") {
		t.Fatalf("缺少 attachment 头: %s", cd)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if string(b) != "data" {
		t.Fatalf("文件内容不符: %q", b)
	}

	// 目录 zip 下载
	resp, _ = http.Get(base + "/download?path=dir")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("zip 应 200, 得到 %d", resp.StatusCode)
	}
	zb, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	zr, err := zip.NewReader(bytes.NewReader(zb), int64(len(zb)))
	if err != nil {
		t.Fatalf("zip 解析失败: %v", err)
	}
	found := false
	for _, f := range zr.File {
		if strings.HasSuffix(f.Name, "g.txt") {
			found = true
		}
	}
	if !found {
		t.Fatal("zip 中未找到 g.txt")
	}
}

func TestUploadGate(t *testing.T) {
	srv, _, root := newTestServer(t, false, false)
	base := "http://" + srv.Addr()

	// 关闭上传 → 403
	upload := func() *http.Response {
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		fw, _ := mw.CreateFormFile("files", "up.txt")
		_, _ = fw.Write([]byte("uploaded"))
		_ = mw.Close()
		req, _ := http.NewRequest(http.MethodPost, base+"/api/upload?path=", &buf)
		req.Header.Set("Content-Type", mw.FormDataContentType())
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		return resp
	}
	if resp := upload(); resp.StatusCode != http.StatusForbidden {
		t.Fatalf("关闭上传应 403, 得到 %d", resp.StatusCode)
	}
	resp := upload()
	resp.Body.Close()

	// 开启上传 → 200 且文件落盘、重名不覆盖
	srv.SetUploadEnabled(true)
	r1 := upload()
	r1.Body.Close()
	r2 := upload()
	r2.Body.Close()
	entries, _ := share.NewFileStore(root).List("")
	var names []string
	for _, e := range entries {
		names = append(names, e.Name)
	}
	if len(names) != 2 {
		t.Fatalf("重名应生成两个文件, 实际: %v", names)
	}
}

func TestStaticAndTokenGatePage(t *testing.T) {
	srv, _, _ := newTestServer(t, false, false)
	base := "http://" + srv.Addr()
	resp, err := http.Get(base + "/")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if !strings.Contains(string(b), "LocalShare") {
		t.Fatal("静态首页内容异常")
	}

	// 鉴权开启时首页返回令牌门
	srv.SetAuthEnabled(true)
	resp2, _ := http.Get(base + "/")
	b2, _ := io.ReadAll(resp2.Body)
	resp2.Body.Close()
	if resp2.StatusCode != http.StatusUnauthorized || !strings.Contains(string(b2), "访问验证") {
		t.Fatal("应返回令牌门页面")
	}
}
