package server

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"localshare/internal/share"
)

// Server 局域网共享 HTTP 服务
type Server struct {
	store  *share.FileStore
	tokens *share.TokenStore
	web    fs.FS

	authEnabled   bool
	uploadEnabled bool

	httpSrv *http.Server
	listener net.Listener
}

// New 创建服务实例。webFS 为浏览器客户端静态资源（embed.FS 子树）
func New(store *share.FileStore, tokens *share.TokenStore, webFS embed.FS, webRoot string, authEnabled, uploadEnabled bool) (*Server, error) {
	sub, err := fs.Sub(webFS, webRoot)
	if err != nil {
		return nil, err
	}
	return &Server{
		store:         store,
		tokens:        tokens,
		web:           sub,
		authEnabled:   authEnabled,
		uploadEnabled: uploadEnabled,
	}, nil
}

// SetAuthEnabled 运行期切换令牌校验
func (s *Server) SetAuthEnabled(v bool) { s.authEnabled = v }

// SetUploadEnabled 运行期切换访客上传开关
func (s *Server) SetUploadEnabled(v bool) { s.uploadEnabled = v }

// Addr 返回实际监听地址
func (s *Server) Addr() string {
	if s.listener == nil {
		return ""
	}
	return s.listener.Addr().String()
}

// Start 在指定端口启动监听
func (s *Server) Start(port int) error {
	if err := s.store.EnsureRoot(); err != nil {
		return err
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/list", s.handleList)
	mux.HandleFunc("/api/upload", s.handleUpload)
	mux.HandleFunc("/download", s.handleDownload)
	mux.HandleFunc("/", s.handleStatic)

	s.httpSrv = &http.Server{
		Handler:      s.authMiddleware(mux),
		ReadTimeout:  0, // 大文件上传不限制整体读超时
		WriteTimeout: 0,
		IdleTimeout:  120 * time.Second,
	}
	l, err := net.Listen("tcp", ":"+strconv.Itoa(port))
	if err != nil {
		return fmt.Errorf("端口 %d 无法监听: %w", port, err)
	}
	s.listener = l
	go func() { _ = s.httpSrv.Serve(l) }()
	return nil
}

// Stop 优雅关闭
func (s *Server) Stop() error {
	if s.httpSrv == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return s.httpSrv.Shutdown(ctx)
}

// authMiddleware 令牌校验：关闭则放行；开启则要求 ?access=<token>
func (s *Server) authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.authEnabled {
			next.ServeHTTP(w, r)
			return
		}
		if s.tokens.Valid(r.URL.Query().Get("access")) {
			next.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusUnauthorized)
		_ = serveTokenGate(w, r)
	})
}

func (s *Server) handleStatic(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	upath := strings.TrimPrefix(r.URL.Path, "/")
	if upath == "" {
		upath = "index.html"
	}
	// 防穿越
	upath = path.Clean(upath)
	if strings.HasPrefix(upath, "..") {
		http.NotFound(w, r)
		return
	}
	f, err := s.web.Open(upath)
	if err != nil {
		// SPA 回退到 index.html
		upath = "index.html"
		f, err = s.web.Open(upath)
		if err != nil {
			http.NotFound(w, r)
			return
		}
	}
	defer f.Close()
	stat, _ := f.Stat()
	if stat.IsDir() {
		http.NotFound(w, r)
		return
	}
	rs, ok := f.(io.ReadSeeker)
	if !ok {
		http.Error(w, "unsupported asset", http.StatusInternalServerError)
		return
	}
	http.ServeContent(w, r, stat.Name(), stat.ModTime(), rs)
}

func writeJSON(w http.ResponseWriter, v interface{}, code int) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, map[string]string{"error": msg}, code)
}

// handleList GET /api/list?path=sub/dir
func (s *Server) handleList(w http.ResponseWriter, r *http.Request) {
	rel := r.URL.Query().Get("path")
	entries, err := s.store.List(rel)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, map[string]interface{}{
		"path":          filepath.ToSlash(rel),
		"entries":       entries,
		"uploadEnabled": s.uploadEnabled,
	}, http.StatusOK)
}
