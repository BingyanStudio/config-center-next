# Config Center Next 前端

前端使用 React Router（SPA Mode）、TypeScript 和 Vite。

## 本地开发

使用 Node.js 24 及 [package.json](package.json) 中指定的 pnpm 版本。在 `frontend/` 下执行：

```sh
pnpm install --frozen-lockfile
pnpm dev
```

开发服务器默认地址为 `http://localhost:5173`。Vite 将 `/api` 和 `/mcp` 请求原样转发到 `http://localhost:8080`；使用其他后端时，在 `.env.development.local` 中设置 `DEV_API_ORIGIN`。

| 命令 | 用途 |
| --- | --- |
| `pnpm typecheck` | 生成路由类型并执行 TypeScript 检查 |
| `pnpm format` | 格式化 TypeScript 和 TSX 文件 |
| `pnpm build` | 构建生产用 SPA，静态产物位于 `build/client/` |

## 配置

默认无需创建环境文件。自定义配置可参考 [`.env.example`](.env.example)：

| 变量 | 默认值 | 用途 |
| --- | --- | --- |
| `VITE_API_URL` | `/api` | 浏览器访问的 API 基础地址，构建时注入。若使用独立域名，后端需允许来自前端的跨域请求。 |
| `DEV_API_ORIGIN` | `http://localhost:8080` | 仅用于 Vite 开发代理，填写后端源地址，不带 `/api`。 |

`VITE_` 变量对浏览器可见，不要填入密钥或令牌。

- **OIDC**：`/oauth` 是登录入口和回调路径。前端通过 `GET /api/login/config` 获取公开配置，使用授权码流程和 PKCE（S256）。后端的 `OIDC_REDIRECT_URL` 必须与身份提供方注册的回调一致，并指向浏览器实际访问的地址（本地默认 `http://localhost:5173/oauth`）。
- **MCP**：客户端连接前端同源的 `/mcp`，后端须启用 `ENABLE_MCP`。登录后在 `/keys` 创建或删除个人 API Key；完整密钥仅在创建时显示。

## 生产构建

在仓库根目录运行 `docker build -t config-center-next .`。[Dockerfile](../Dockerfile) 将 `build/client/` 打包到 `/web/`，由 Go 在 `8080` 端口提供 SPA 和 API，无需独立的前端服务。生产环境如需覆盖 `VITE_API_URL`，请在构建镜像前配置（例如 `frontend/.env.production.local`），而不是在容器启动时设置。

## 界面定制

| 文件 | 可调整内容 |
| --- | --- |
| [`config/brand.ts`](config/brand.ts) | 站点名称、Logo、favicon、顶栏标识和深浅色主题的主色 |
| [`config/layout.ts`](config/layout.ts) | 侧栏宽度和全局圆角 |
| [`config/editor.ts`](config/editor.ts) | Monaco 主题、字体和编辑器选项 |

品牌静态资源放在 `public/` 下，使用站点根路径引用（如 `/branding/logo.svg`）。修改配置后需重新构建。
