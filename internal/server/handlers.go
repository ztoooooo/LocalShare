package server

import (
	"archive/zip"
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
)

// handleDownload GET /download?path=xxx  文件直接下载，目录流式 zip
func (s *Server) handleDownload(w http.ResponseWriter, r *http.Request) {
	rel := r.URL.Query().Get("path")
	abs, err := s.store.SafePath(rel)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "非法路径")
		return
	}
	info, err := os.Stat(abs)
	if err != nil {
		writeErr(w, http.StatusNotFound, "文件不存在")
		return
	}
	if info.IsDir() {
		s.serveZip(w, r, abs, info.Name())
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", contentDisposition(info.Name()))
	http.ServeFile(w, r, abs)
}

// serveZip 流式打包目录为 zip，不产生临时文件
func (s *Server) serveZip(w http.ResponseWriter, r *http.Request, root, baseName string) {
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", contentDisposition(baseName+".zip"))
	zw := zip.NewWriter(w)
	defer zw.Close()

	err := filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		// 客户端断开时尽早退出
		if r.Context().Err() != nil {
			return r.Context().Err()
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		name := filepath.ToSlash(filepath.Join(baseName, rel))
		if info.IsDir() {
			_, err := zw.Create(name + "/")
			return err
		}
		hdr, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		hdr.Name = name
		hdr.Method = zip.Deflate
		out, err := zw.CreateHeader(hdr)
		if err != nil {
			return err
		}
		f, err := os.Open(p)
		if err != nil {
			return err
		}
		defer f.Close()
		_, err = io.Copy(out, f)
		return err
	})
	if err != nil && !errors.Is(err, context.Canceled) {
		// 响应头已提交，只能中断输出
		return
	}
}

// handleUpload POST /api/upload?path=xxx  multipart/form-data, field: files
func (s *Server) handleUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "仅支持 POST")
		return
	}
	if !s.uploadEnabled {
		writeErr(w, http.StatusForbidden, "管理员未开启访客上传")
		return
	}
	rel := r.URL.Query().Get("path")
	if err := r.ParseMultipartForm(2 << 30); err != nil { // 2GB 内存上限，超出转临时文件
		writeErr(w, http.StatusBadRequest, "解析上传数据失败: "+err.Error())
		return
	}
	files := r.MultipartForm.File["files"]
	if len(files) == 0 {
		writeErr(w, http.StatusBadRequest, "未选择文件")
		return
	}
	saved := make([]string, 0, len(files))
	for _, fh := range files {
		f, err := fh.Open()
		if err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		name, err := s.store.SaveUpload(rel, fh.Filename, f)
		f.Close()
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		saved = append(saved, name)
	}
	writeJSON(w, map[string]interface{}{"saved": saved}, http.StatusOK)
}

func contentDisposition(filename string) string {
	// RFC 5987 处理中文文件名
	return "attachment; filename*=UTF-8''" + url.PathEscape(filename)
}
