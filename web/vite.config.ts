import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";

// 静态产物输出到 dist/,由 Go 程序通过 //go:embed 嵌入并托管。
// 开发期把 /api 与短链解析请求代理到本地 Go 服务,避免跨域。
export default defineConfig({
  plugins: [react(), tailwindcss()],
  base: "/",
  build: {
    outDir: "dist",
    emptyOutDir: true,
    target: "es2022",
  },
  server: {
    proxy: {
      "/api": "http://localhost:61021",
    },
  },
});
