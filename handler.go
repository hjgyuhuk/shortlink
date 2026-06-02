package main

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"strings"
)

// NewRouter 构建 HTTP 路由。
//
// host 为可选的对外域名前缀:
//   - 不为空时,生成的 short_url 始终使用该值(适合固定域名部署、反代场景)
//   - 为空时,从当前请求的 Host / X-Forwarded-* 派生,适合本地或多入口访问
//
// pass 提供"形态保持型"短链(youtube / x.com 等),可传 nil 表示关闭。
func NewRouter(svc *Service, static fs.FS, host string, pass *Passthrough) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/shorten", handleShorten(svc, host, pass))
	mux.Handle("GET /", handleRoot(svc, static, pass))
	return logging(mux)
}

type shortenRequest struct {
	URL string `json:"url"`
}

type shortenResponse struct {
	Code     string `json:"code"`
	ShortURL string `json:"short_url"`
	LongURL  string `json:"long_url"`
	Existed  bool   `json:"existed"`
	Kind     string `json:"kind,omitempty"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func handleShorten(svc *Service, configuredHost string, pass *Passthrough) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req shortenRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid request body"})
			return
		}
		clean := strings.TrimSpace(req.URL)
		if err := validateURL(clean); err != nil {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
			return
		}
		base := baseURL(r, configuredHost)

		if u, err := url.Parse(clean); err == nil {
			if rel, ok := pass.Shorten(u); ok {
				writeJSON(w, http.StatusOK, shortenResponse{
					Code:     rel[1:], // 去掉 leading "/",作为标识,如 "yt/OOtYT1sAN78"
					ShortURL: base + rel,
					LongURL:  clean,
					Existed:  false,
					Kind:     "passthrough",
				})
				return
			}
		}

		result, err := svc.Shorten(clean)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, shortenResponse{
			Code:     result.Code,
			ShortURL: base + "/" + result.Code,
			LongURL:  result.LongURL,
			Existed:  result.Existed,
			Kind:     "stored",
		})
	}
}

// baseURL 推导短链的对外前缀。
//
// 优先级:
//  1. 显式配置 (-host / HOST):反代或固定域名场景下覆盖一切
//  2. X-Forwarded-Proto / X-Forwarded-Host:典型反代头
//  3. r.TLS != nil ? https : http  与  r.Host
//
// 仅适配常见场景,不做严格的 IP 白名单校验;若你的反代不能保证去除外部
// 伪造的 X-Forwarded-* 头,请显式配置 `-host`。
func baseURL(r *http.Request, configured string) string {
	if configured != "" {
		return strings.TrimRight(configured, "/")
	}
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	if p := r.Header.Get("X-Forwarded-Proto"); p != "" {
		scheme = strings.SplitN(p, ",", 2)[0]
		scheme = strings.TrimSpace(scheme)
	}
	host := r.Host
	if h := r.Header.Get("X-Forwarded-Host"); h != "" {
		host = strings.SplitN(h, ",", 2)[0]
		host = strings.TrimSpace(host)
	}
	return scheme + "://" + host
}

// handleRoot 同时处理短链解析、passthrough 透传与静态资源。
//
// 判定规则(按顺序):
//  1. "/"                            → 静态首页(SPA)
//  2. 路径首段是 passthrough prefix   → 用配置还原原始 URL 并 302(优先于静态资源)
//  3. 包含 '.' 或 '/'(如 /assets/*、/favicon.svg)→ 静态资源
//  4. 单段无后缀                       → 视作短码,查 bbolt
//  5. 其它                            → 404
func handleRoot(svc *Service, static fs.FS, pass *Passthrough) http.Handler {
	files := http.FileServerFS(static)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		if p == "/" {
			files.ServeHTTP(w, r)
			return
		}

		trimmed := strings.TrimPrefix(p, "/")
		first, rest, hasMore := strings.Cut(trimmed, "/")

		if target, ok := pass.Resolve(first, rest, r.URL.RawQuery, r.URL.Fragment); ok {
			http.Redirect(w, r, target, http.StatusFound)
			return
		}

		if looksLikeAsset(p) {
			files.ServeHTTP(w, r)
			return
		}

		if hasMore {
			http.NotFound(w, r)
			return
		}

		target, err := svc.Resolve(first)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				http.NotFound(w, r)
				return
			}
			log.Printf("resolve %q failed: %v", first, err)
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, target, http.StatusFound)
	})
}

func looksLikeAsset(path string) bool {
	trimmed := strings.TrimPrefix(path, "/")
	return strings.ContainsAny(trimmed, "/.")
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(sw, r)
		log.Printf("%s %s -> %d", r.Method, r.URL.Path, sw.status)
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (s *statusWriter) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}
