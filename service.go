package main

import (
	"errors"
	"net/url"
	"strings"
)

// ErrInvalidURL 表示输入的 URL 不合法。
var ErrInvalidURL = errors.New("invalid url")

// Service 协调 store 与编码器,完成短链生成与解析。
//
// 注意: short URL 的拼接交给 HTTP 层完成,这样可以根据当前请求的 Host
// 派生真实域名,避免 service 持有写死的 host。
type Service struct {
	store *Store
}

func NewService(store *Store) *Service {
	return &Service{store: store}
}

// ShortenResult 返回短链生成结果。
type ShortenResult struct {
	Code    string
	LongURL string
	Existed bool
}

// Shorten 校验并生成短链。
func (s *Service) Shorten(raw string) (ShortenResult, error) {
	raw = strings.TrimSpace(raw)
	if err := validateURL(raw); err != nil {
		return ShortenResult{}, err
	}
	code, existed, err := s.store.Save(raw, EncodeID)
	if err != nil {
		return ShortenResult{}, err
	}
	return ShortenResult{Code: code, LongURL: raw, Existed: existed}, nil
}

// Resolve 通过短码解析原始 URL。
func (s *Service) Resolve(code string) (string, error) {
	return s.store.Lookup(code)
}

func validateURL(raw string) error {
	if raw == "" {
		return ErrInvalidURL
	}
	u, err := url.Parse(raw)
	if err != nil {
		return ErrInvalidURL
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return ErrInvalidURL
	}
	if u.Host == "" {
		return ErrInvalidURL
	}
	return nil
}
