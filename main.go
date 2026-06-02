package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
)

const defaultConfigName = "shortlink.toml"

func main() {
	cfg := parseConfig()

	store, err := OpenStore(cfg.DBPath)
	if err != nil {
		log.Fatalf("open store %q: %v", cfg.DBPath, err)
	}
	defer store.Close()

	svc := NewService(store)

	configPath := resolveConfigPath(cfg.Config)
	pass, err := LoadPassthrough(configPath)
	if err != nil {
		log.Fatalf("load passthrough: %v", err)
	}
	pre, dom := pass.RuleCount()
	if configPath != "" {
		log.Printf("passthrough config: %s (%d prefix(es), %d domain(s))", configPath, pre, dom)
	} else {
		log.Printf("passthrough disabled (no %s found)", defaultConfigName)
	}

	static, err := staticFS()
	if err != nil {
		log.Fatalf("load embedded assets: %v", err)
	}

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           NewRouter(svc, static, cfg.Host, pass),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		host := cfg.Host
		if host == "" {
			host = "auto (from request)"
		}
		log.Printf("shortlink listening on %s (db=%s host=%s)", cfg.Addr, cfg.DBPath, host)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("http serve: %v", err)
		}
	}()

	waitForSignal()

	log.Println("shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("shutdown: %v", err)
	}
}

type config struct {
	Addr   string
	DBPath string
	Host   string
	Config string
}

func parseConfig() config {
	var cfg config
	flag.StringVar(&cfg.Addr, "addr", envOr("ADDR", ":61021"), "HTTP listen address")
	flag.StringVar(&cfg.DBPath, "db", envOr("DB", "shortlink.db"), "bbolt database file path")
	flag.StringVar(&cfg.Host, "host", envOr("HOST", ""), "public host prefix override (e.g. https://s.li). Empty means derive from request Host / X-Forwarded-*")
	flag.StringVar(&cfg.Config, "config", envOr("CONFIG", ""), "path to TOML config (optional, enables passthrough rules)")
	flag.Parse()
	return cfg
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// resolveConfigPath 决定实际要加载的配置文件路径:
//
//  1. 显式传入(flag 或 env)→ 直接使用
//  2. 自动发现:依次检查可执行文件同目录、当前工作目录
//     找到 shortlink.toml 就用,都找不到则返回空(功能关闭)
func resolveConfigPath(explicit string) string {
	if explicit != "" {
		return explicit
	}
	candidates := []string{}
	if exe, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Join(filepath.Dir(exe), defaultConfigName))
	}
	if wd, err := os.Getwd(); err == nil {
		candidates = append(candidates, filepath.Join(wd, defaultConfigName))
	}
	for _, p := range candidates {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

func waitForSignal() {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
	<-ch
}
