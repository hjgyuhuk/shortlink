package main

import (
	"embed"
	"io/fs"
)

//go:embed web/dist
var webDist embed.FS

// staticFS 返回 web/dist 子目录的 fs.FS 视图,作为静态资源根。
//
// 前端构建产物结构(由 Vite 生成):
//
//	web/dist/index.html
//	web/dist/assets/*.{js,css}
//	web/dist/favicon.svg
func staticFS() (fs.FS, error) {
	return fs.Sub(webDist, "web/dist")
}
