# shortlink

基于 Go 1.26 + [bbolt](https://github.com/etcd-io/bbolt) v1.4.3 的简单短链接服务,
内置 React + [Kumo UI](https://kumo-ui.com) 前端,所有静态资源通过 `//go:embed`
打包进同一个 Go 二进制,部署只需分发一个文件。

## 短码算法

`自增ID + 盐值混淆 + Base62`:

1. **自增 ID**: 由 bbolt bucket 自带的 `NextSequence()` 在写事务中分配,天然唯一、单调递增。
2. **盐值混淆**: `mixed = uint32(id + offset) * 0x9E3779B1` (uint32 自然溢出)。
   `0x9E3779B1` 是 Knuth 黄金比例乘数,与 `2^32` 互质,因此在 uint32 空间上是双射,
   保证相邻 ID 被打散为完全不同的短码,避免可预测、可遍历。
3. **Base62**: 将混淆后的 32 位整数用 `0-9a-zA-Z` 编码,生成 1~6 字符的短码。

## 数据布局

bbolt 使用两个 bucket:

| bucket  | key      | value | 用途                          |
| ------- | -------- | ----- | ----------------------------- |
| `links` | 短码     | URL   | 短链解析(`GET /{code}`)       |
| `meta`  | 原始 URL | 短码  | 反查,避免同一 URL 重复入库   |

## API

```
POST /api/shorten
Content-Type: application/json

{"url": "https://example.com/some/very/long/path?x=1"}
```

响应(`kind` 指明是普通短链还是 passthrough 透传):

```json
{
  "code": "33we0h",
  "short_url": "http://<当前请求的 Host>/33we0h",
  "long_url": "https://example.com/some/very/long/path?x=1",
  "existed": false,
  "kind": "stored"
}
```

`short_url` 默认基于当前请求的协议与 `Host` 头派生(支持 `X-Forwarded-Proto` / `X-Forwarded-Host`),
也可以通过 `-host` flag 强制覆盖,详见下文。

访问短链:

```
GET /{code}               -> 302 redirect to long_url
GET /{prefix}/{rest...}   -> 302 redirect to https://{canonical}/{rest...}
```

## 路由

| 路径                        | 方法 | 处理                                       |
| --------------------------- | ---- | ------------------------------------------ |
| `/`                         | GET  | 嵌入式 SPA 首页                            |
| `/assets/*`, `/favicon.svg` | GET  | Vite 构建产物,由 `embed.FS` 提供           |
| `/api/shorten`              | POST | 生成短链                                   |
| `/{code}`                   | GET  | Base62 短链 302 跳转;不存在返回 404        |
| `/{prefix}/{rest...}`       | GET  | passthrough 透传 302(见下)                 |

判定逻辑:首段是 passthrough prefix → 透传;含 `.` 或 `/` 的剩余请求视为静态资源;
其它单段路径视为短码。

## 透传短链(passthrough)

通过 `-config <file.toml>` 加载映射规则,把命中域名的 URL 改写为"形态保持"形式
——只替换 host,路径 / query / fragment 原样保留,服务端无状态、可逆推。

```toml
# shortlink.toml
[[passthrough]]
prefix  = "yt"
domains = ["youtu.be", "youtube.com", "m.youtube.com"]

[[passthrough]]
prefix  = "x"
domains = ["x.com", "twitter.com"]

[[passthrough]]
prefix  = "gh"
domains = ["github.com"]
```

效果:

| 原始 URL                                              | 短链                                    |
| ----------------------------------------------------- | --------------------------------------- |
| `https://youtu.be/OOtYT1sAN78?t=1`                    | `http://host/yt/OOtYT1sAN78?t=1`        |
| `https://youtube.com/iPzV2KxtpX0?t=1044`              | `http://host/yt/iPzV2KxtpX0?t=1044`     |
| `https://x.com/elonmusk/status/1234567890`            | `http://host/x/elonmusk/status/1234567890` |
| `https://github.com/golang/go/issues/1`              | `http://host/gh/golang/go/issues/1`     |

反向解析使用 `domains` 列表的**第一个**作为规范域名。
例如 `/yt/X` 会 302 到 `https://youtu.be/X`(而不是 `youtube.com`),
所以应把真正可用的域名放在第一位。详细示例见 `shortlink.example.toml`。

不传 `-config` 时,整个 passthrough 逻辑关闭,所有 URL 走默认 Base62 短码。

## 项目结构

```
shortlink/
├── codec.go                  # 自增ID + 盐值混淆 + Base62
├── store.go                  # bbolt 持久化
├── service.go                # 业务编排与 URL 校验
├── passthrough.go            # 域名 → prefix 映射(TOML 加载 / 缩写 / 还原)
├── handler.go                # HTTP 路由(API + SPA + 短链 + passthrough)
├── embed.go                  # //go:embed web/dist
├── main.go                   # 入口、配置、优雅退出
├── shortlink.example.toml    # passthrough 配置示例
├── web/                      # 前端项目
│   ├── src/
│   │   ├── App.tsx           # 主界面: 表单 / 结果 / 历史
│   │   ├── lib/
│   │   │   ├── api.ts        # /api/shorten 调用
│   │   │   └── history.ts    # localStorage 历史
│   │   └── styles.css
│   ├── package.json
│   ├── vite.config.ts
│   └── dist/                 # Vite 产物(被 //go:embed 嵌入,需要提交)
└── Makefile
```

## 构建与运行

需要 Go 1.26+、Node 20+、pnpm。

```bash
make build        # 等价于 pnpm --prefix web build && go build -o shortlink .
./shortlink                                   # 默认监听 :61021,纯 Base62
./shortlink -config shortlink.toml            # 启用 passthrough
```

自定义端口与对外域名:

```bash
./shortlink -addr :9090
HOST=https://s.li ./shortlink                 # 强制覆盖 short_url 前缀
ADDR=:9090 ./shortlink
```

## 配置

| flag      | env      | 默认值          | 说明                                                                       |
| --------- | -------- | --------------- | -------------------------------------------------------------------------- |
| `-addr`   | `ADDR`   | `:61021`        | HTTP 监听地址                                                              |
| `-db`     | `DB`     | `shortlink.db`  | bbolt 数据库文件                                                           |
| `-host`   | `HOST`   | *(空)*          | 短链对外前缀的强制覆盖,如 `https://s.li`;留空时按下文规则自动派生        |
| `-config` | `CONFIG` | *(空)*          | TOML 配置文件路径;启用后即支持 passthrough 透传短链                       |

### `short_url` 的派生规则

按优先级:

1. **`-host` / `HOST`**: 显式配置,完全覆盖
2. **`X-Forwarded-Proto` + `X-Forwarded-Host`**: 反代头(只取首个值)
3. **`r.TLS != nil ? https : http`** + **`Host` 头**: 直连场景

也就是说,无论你通过 `http://localhost:61021`、`http://192.168.1.5:61021`,
还是经反向代理走 `https://s.example.com` 访问,返回的 `short_url`
都会自动用当前域名,无需重启切换配置。

> 注意:如果你的反代不能保证清洗外部伪造的 `X-Forwarded-*` 头,请显式设置
> `-host` 锁死域名,避免被伪造的请求污染生成结果。

## 前端开发

```bash
# 终端 1: Go 后端
go run .

# 终端 2: Vite dev server (默认 :5173,/api 自动反代到 :61021)
make dev-web
```

修改前端后,提交前先执行 `make web` 重建 `web/dist/` 并一起 commit,
这样使用方 `go build` 就能拿到最新前端。

## 容量

32 位空间可容纳约 43 亿条短链,对简单场景足够。
如需更大容量,可调整 `codec.go` 中的 `saltMultiplier` / mask 至 40 或 64 位。

> 透传短链(passthrough)不进数据库,不消耗短码空间。
