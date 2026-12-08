package main

import (
	"encoding/base64"

	"github.com/pkg/browser"
)

// b64 将字节切片编码为 base64 字符串
func b64(b []byte) string {
	return base64.StdEncoding.EncodeToString(b)
}

// openBrowser 调用系统默认浏览器打开 URL
func openBrowser(rawURL string) error {
	return browser.OpenURL(rawURL)
}
