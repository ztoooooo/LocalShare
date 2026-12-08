package main

import (
	"context"
	"embed"
	"errors"
	"fmt"
	stdruntime "runtime"

	"github.com/skip2/go-qrcode"
	"github.com/wailsapp/wails/v2/pkg/runtime"

	"localshare/internal/server"
	"localshare/internal/share"
)

// Status 服务运行状态，返回给前端
type Status struct {
	Running       bool     `json:"running"`
	Port          int      `json:"port"`
	ShareDir      string   `json:"shareDir"`
	AuthEnabled   bool     `json:"authEnabled"`
	UploadEnabled bool     `json:"uploadEnabled"`
	Token         string   `json:"token"`
	IPs           []string `json:"ips"`
	URLs          []string `json:"urls"`
}

// App 应用绑定结构
type App struct {
	ctx    context.Context
	cfg    *share.Config
	tokens *share.TokenStore
	store  *share.FileStore
	srv    *server.Server
}

//go:embed all:webclient
var webFS embed.FS

// NewApp 创建应用实例并加载配置
func NewApp() *App {
	cfg := share.LoadConfig()
	return &App{
		cfg:    cfg,
		tokens: share.NewTokenStore(),
		store:  share.NewFileStore(cfg.ShareDir),
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// GetConfig 返回当前配置（不含令牌，令牌通过 GetStatus 获取）
func (a *App) GetConfig() share.Config {
	return *a.cfg
}

// GetStatus 返回完整运行状态
func (a *App) GetStatus() Status {
	st := Status{
		Running:       a.srv != nil,
		Port:          a.cfg.Port,
		ShareDir:      a.cfg.ShareDir,
		AuthEnabled:   a.cfg.AuthEnabled,
		UploadEnabled: a.cfg.UploadEnabled,
		Token:         a.tokens.Get(),
		IPs:           share.LanIPs(),
	}
	for _, ip := range st.IPs {
		st.URLs = append(st.URLs, a.buildURL(ip))
	}
	return st
}

func (a *App) buildURL(ip string) string {
	u := fmt.Sprintf("http://%s:%d/", ip, a.cfg.Port)
	if a.cfg.AuthEnabled {
		u += "?access=" + a.tokens.Get()
	}
	return u
}

// PickDirectory 打开原生目录选择器
func (a *App) PickDirectory() (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "选择共享文件存放目录",
	})
}

// PickFiles 打开原生文件选择器（多选）
func (a *App) PickFiles() ([]string, error) {
	return runtime.OpenMultipleFilesDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "选择要共享的文件",
	})
}

// StartServer 校验配置并启动共享服务
func (a *App) StartServer(port int, shareDir string) (Status, error) {
	if a.srv != nil {
		return a.GetStatus(), errors.New("服务已在运行")
	}
	if port < 1024 || port > 65535 {
		return Status{}, errors.New("端口须在 1024–65535 之间")
	}
	if shareDir == "" {
		shareDir = share.DefaultShareDir()
	}
	a.cfg.Port = port
	a.cfg.ShareDir = shareDir
	a.store = share.NewFileStore(shareDir)
	if err := a.store.EnsureRoot(); err != nil {
		return Status{}, fmt.Errorf("创建共享目录失败: %w", err)
	}
	if !share.PortFree(port) {
		return Status{}, fmt.Errorf("端口 %d 已被占用，请更换端口", port)
	}
	srv, err := server.New(a.store, a.tokens, webFS, "webclient", a.cfg.AuthEnabled, a.cfg.UploadEnabled)
	if err != nil {
		return Status{}, err
	}
	if err := srv.Start(port); err != nil {
		return Status{}, err
	}
	a.srv = srv
	if err := a.cfg.Save(); err != nil {
		runtime.LogWarningf(a.ctx, "配置持久化失败: %v", err)
	}
	return a.GetStatus(), nil
}

// StopServer 停止服务并回到设置视图
func (a *App) StopServer() error {
	if a.srv == nil {
		return nil
	}
	err := a.srv.Stop()
	a.srv = nil
	return err
}

// SetAuthEnabled 切换令牌开关并持久化
func (a *App) SetAuthEnabled(enabled bool) (Status, error) {
	a.cfg.AuthEnabled = enabled
	if a.srv != nil {
		a.srv.SetAuthEnabled(enabled)
	}
	_ = a.cfg.Save()
	return a.GetStatus(), nil
}

// SetUploadEnabled 切换访客上传开关并持久化
func (a *App) SetUploadEnabled(enabled bool) (Status, error) {
	a.cfg.UploadEnabled = enabled
	if a.srv != nil {
		a.srv.SetUploadEnabled(enabled)
	}
	_ = a.cfg.Save()
	return a.GetStatus(), nil
}

// RefreshToken 刷新令牌，旧令牌立即失效
func (a *App) RefreshToken() (Status, error) {
	if err := a.tokens.Refresh(); err != nil {
		return Status{}, err
	}
	return a.GetStatus(), nil
}

// ListEntries 列举共享目录内指定相对路径的条目
func (a *App) ListEntries(rel string) ([]share.Entry, error) {
	return a.store.List(rel)
}

// AddFiles 将外部文件复制进共享目录
func (a *App) AddFiles(srcPaths []string, rel string) ([]string, error) {
	names := make([]string, 0, len(srcPaths))
	for _, p := range srcPaths {
		name, err := a.store.CopyInto(rel, p)
		if err != nil {
			return names, fmt.Errorf("复制 %s 失败: %w", p, err)
		}
		names = append(names, name)
	}
	return names, nil
}

// AddFolder 将外部目录递归复制进共享目录
func (a *App) AddFolder(folderPath, rel string) (string, error) {
	if folderPath == "" {
		d, err := a.PickDirectory()
		if err != nil || d == "" {
			return "", err
		}
		folderPath = d
	}
	return a.store.CopyInto(rel, folderPath)
}

// DeleteEntry 删除单个条目
func (a *App) DeleteEntry(rel string) error {
	return a.store.Delete(rel)
}

// ClearAll 清空共享根目录
func (a *App) ClearAll() error {
	return a.store.Clear()
}

// QRCode 为指定 URL 生成 PNG data URL
func (a *App) QRCode(rawURL string) (string, error) {
	png, err := qrcode.Encode(rawURL, qrcode.Medium, 240)
	if err != nil {
		return "", err
	}
	return "data:image/png;base64," + b64(png), nil
}

// OpenInBrowser 调用系统浏览器打开地址
func (a *App) OpenInBrowser(rawURL string) error {
	return openBrowser(rawURL)
}

// Platform 返回运行平台，供前端展示
func (a *App) Platform() string {
	return stdruntime.GOOS
}
