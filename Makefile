.PHONY: build web go run dev clean

# 一键发布构建:先构建前端静态产物,再编译嵌入了产物的 Go 二进制
build: web go

# 前端构建产物 -> web/dist (会被 //go:embed 嵌入到 Go 二进制中)
web:
	pnpm --prefix web install --frozen-lockfile
	pnpm --prefix web build

# Go 二进制
go:
	go build -o shortlink .

# 启动服务(假定前端已构建过)
run: go
	./shortlink

# 本地开发:Go 服务监听 :8080,Vite dev server 监听 :5173 并把 /api 反代到 :8080
# 两个终端分别运行 `make run` 与 `make dev-web`
dev-web:
	pnpm --prefix web dev

clean:
	rm -f shortlink shortlink.db
	rm -rf web/dist web/node_modules
