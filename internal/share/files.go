package share

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Entry 文件 / 目录条目
type Entry struct {
	Name    string    `json:"name"`
	Path    string    `json:"path"` // 相对于共享根的 POSIX 风格路径
	IsDir   bool      `json:"isDir"`
	Size    int64     `json:"size"`
	ModTime time.Time `json:"modTime"`
}

// FileStore 以共享根目录为唯一可访问边界的文件操作集合
type FileStore struct {
	Root string
}

func NewFileStore(root string) *FileStore {
	return &FileStore{Root: filepath.Clean(root)}
}

// EnsureRoot 确保共享根目录存在
func (s *FileStore) EnsureRoot() error {
	return os.MkdirAll(s.Root, 0o755)
}

// SafePath 将相对路径解析为根目录内的绝对路径，禁止路径穿越
func (s *FileStore) SafePath(rel string) (string, error) {
	rel = strings.TrimPrefix(filepath.ToSlash(rel), "/")
	clean := filepath.Clean("/" + rel) // 前置 / 阻止绝对路径逃逸
	abs := filepath.Join(s.Root, clean)
	root := s.Root
	if abs != root && !strings.HasPrefix(abs, root+string(os.PathSeparator)) {
		return "", errors.New("非法路径")
	}
	return abs, nil
}

// relPath 将绝对路径转为相对根的 POSIX 路径
func (s *FileStore) relPath(abs string) string {
	rel, err := filepath.Rel(s.Root, abs)
	if err != nil {
		return ""
	}
	return filepath.ToSlash(rel)
}

// List 列举目录内容，文件夹优先、名称字典序
func (s *FileStore) List(rel string) ([]Entry, error) {
	dir, err := s.SafePath(rel)
	if err != nil {
		return nil, err
	}
	infos, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	entries := make([]Entry, 0, len(infos))
	for _, info := range infos {
		full := filepath.Join(dir, info.Name())
		var size int64
		var modTime time.Time
		if fi, err := info.Info(); err == nil {
			size = fi.Size()
			modTime = fi.ModTime()
		}
		entries = append(entries, Entry{
			Name:    info.Name(),
			Path:    s.relPath(full),
			IsDir:   info.IsDir(),
			Size:    size,
			ModTime: modTime,
		})
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].IsDir != entries[j].IsDir {
			return entries[i].IsDir
		}
		return strings.ToLower(entries[i].Name) < strings.ToLower(entries[j].Name)
	})
	return entries, nil
}

// UniqueName 在目标目录中生成不重名的名称，规则：name(1).ext
func UniqueName(dir, name string) string {
	target := filepath.Join(dir, name)
	if _, err := os.Stat(target); os.IsNotExist(err) {
		return name
	}
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	for i := 1; ; i++ {
		cand := filepath.Join(dir, base+"("+itoa(i)+")"+ext)
		if _, err := os.Stat(cand); os.IsNotExist(err) {
			return base + "(" + itoa(i) + ")" + ext
		}
	}
}

// CopyInto 将外部文件或目录复制到共享目录 rel 下，自动处理重名，返回复制后的条目名
func (s *FileStore) CopyInto(rel, srcPath string) (string, error) {
	info, err := os.Stat(srcPath)
	if err != nil {
		return "", err
	}
	dstDir, err := s.SafePath(rel)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dstDir, 0o755); err != nil {
		return "", err
	}
	name := UniqueName(dstDir, info.Name())
	dst := filepath.Join(dstDir, name)
	if info.IsDir() {
		err = copyDir(srcPath, dst)
	} else {
		err = copyFile(srcPath, dst)
	}
	return name, err
}

// SaveUpload 将上传内容保存到 rel 目录，自动重名
func (s *FileStore) SaveUpload(rel, name string, r io.Reader) (string, error) {
	dstDir, err := s.SafePath(rel)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dstDir, 0o755); err != nil {
		return "", err
	}
	name = filepath.Base(filepath.Clean(name))
	name = UniqueName(dstDir, name)
	dst := filepath.Join(dstDir, name)
	f, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return "", err
	}
	defer f.Close()
	if _, err := io.Copy(f, r); err != nil {
		return "", err
	}
	return name, nil
}

// Delete 删除共享目录内的某个条目
func (s *FileStore) Delete(rel string) error {
	abs, err := s.SafePath(rel)
	if err != nil {
		return err
	}
	if abs == s.Root {
		return errors.New("不能删除共享根目录")
	}
	return os.RemoveAll(abs)
}

// Clear 清空共享根目录但保留根目录本身
func (s *FileStore) Clear() error {
	if err := s.EnsureRoot(); err != nil {
		return err
	}
	infos, err := os.ReadDir(s.Root)
	if err != nil {
		return err
	}
	for _, info := range infos {
		if err := os.RemoveAll(filepath.Join(s.Root, info.Name())); err != nil {
			return err
		}
	}
	return nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Sync()
}

func copyDir(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, info.Mode())
		}
		return copyFile(path, target)
	})
}
