package share

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
)

// TokenStore 内存态访问令牌存储
type TokenStore struct {
	mu    sync.RWMutex
	token string
}

// NewTokenStore 创建并立即生成一个令牌
func NewTokenStore() *TokenStore {
	t := &TokenStore{}
	_ = t.Refresh()
	return t
}

// Refresh 生成 24 字节随机十六进制令牌（48 个字符），返回新令牌
func (t *TokenStore) Refresh() error {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return err
	}
	t.mu.Lock()
	t.token = hex.EncodeToString(b)
	t.mu.Unlock()
	return nil
}

// Get 返回当前令牌
func (t *TokenStore) Get() string {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.token
}

// Valid 校验令牌是否匹配
func (t *TokenStore) Valid(v string) bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return v != "" && v == t.token
}
