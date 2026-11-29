# config-center-next-fe

这是配置中心的新前端

## 技术栈

- [React Router 8.5.1](https://reactrouter.com/)（SPA 模式）
- React 19.3.1 + TypeScript
- Tailwind CSS v4 + Shadcn UI + Base UI
- Zustand
- TanStack Query v5 + TanStack Table v9
- Vite 8.3.8 + pnpm 12
- DM Sans + IBM Plex Mono

## 页面路由结构

| 路由 | 说明 |
|------|------|
| `/` | 首页 |
| `/login` | 旧登录入口，跳转至 `/oauth` |
| `/oauth` | OIDC 回调处理 |
| `/session` | 旧会话页面地址，跳转至首页 |
| `/keys` | MCP 地址与个人 API Key 管理 |
| `/:appName` | 应用详情页 |
| `/:appName/schemas` | Schema 配置管理 |
| `/:appName/client` | Client 配置查看 |
| `/:appName/:version` | 指定版本的配置管理 |

登录后可通过侧栏账户菜单查看会话状态并重新认证。`/keys` 需要登录，API Key 支持查看列表、新增和删除；完整 key
仅在新增成功的弹窗中显示一次，请立即保存，关闭后无法再次查看。前端不会将完整 key
写入本地存储或查询缓存。

OIDC 登录使用授权码及 PKCE（S256）。回调时校验并一次性消费当前标签页中的
登录状态，再将 `code` 和对应的 `code_verifier` 发给后端 `/login` 换取会话。

MCP 客户端使用当前站点的 `/mcp` 地址。Vite 和 Nginx 都会将其转发至后端的 `/mcp`；`/api/mcp` 也兼容同一路由。后端需要启用 MCP。

## 本地开发

### 环境要求

- Node.js 22.22+（推荐 Node.js 24，与 Docker 构建环境一致）
- pnpm 12（可通过 Corepack 启用）

### 安装依赖

```bash
pnpm install
```

### 启动开发服务器

```bash
pnpm dev
```

默认在 `http://localhost:5173` 启动。Vite 默认代理到 `http://localhost:8080`：例如 `/api/health` 转发到后端的 `/health`，`/mcp` 原样转发。

如需使用其他后端，在 `.env.development.local` 中设置 `DEV_API_ORIGIN`。如果目标网关统一使用 `/api` 前缀，可以设置 `DEV_API_ORIGIN=https://api.example.org/api`。

若从本地页面完成 OIDC 登录，后端返回的回调地址须是 `http://localhost:5173/oauth`，且已在身份服务注册；代理不会改写回调地址。

### 构建生产版本

```bash
pnpm build
```

产物位于 `build/client`，可由 Nginx 等静态服务器托管，并将页面路由回退到 `index.html`。Monaco 编辑器和所需的 worker 随构建产物一起交付，不需要在运行时访问公共 CDN。

### 代码格式化

```bash
pnpm format
```

### 类型检查

```bash
pnpm typecheck
```

## 环境变量配置

可参考 `.env.example` 创建本地配置文件；使用默认地址时不需要设置环境变量。

| 变量名 | 说明 | 示例 |
|--------|------|------|
| `VITE_API_URL` | 浏览器访问的 API 基础地址，构建时注入；默认 `/api`，健康检查也使用此地址 | `/api` |
| `DEV_API_ORIGIN` | 可选，Vite 开发代理的目标 URL，可带网关路径前缀 | `http://localhost:8080` |

OIDC 的 authority、Client ID 和回调地址在运行时从后端 `GET /login/config` 获取，无需在前端构建时配置。后端配置的回调地址需与当前前端环境匹配。

如果改用独立 API 域名，后端需要允许前端来源发起跨域请求；MCP 地址仍是前端同源的 `/mcp`。`VITE_` 变量会暴露给浏览器，不要放入密钥或令牌。

## 自托管

从前端目录运行 `docker build -t config-center-web .`。前端容器应与后端处于同一 Docker 网络；例如：

```bash
docker run --rm --network config-center -p 8081:80 \
  -e BACKEND_HOST=backend:8080 config-center-web
```

将 `config-center` 和 `backend:8080` 替换为实际网络和后端的 `主机:端口`（不带协议或路径）。镜像通过 HTTP 连接后端，浏览器走同源 `/api` 和 `/mcp`。默认不信任外部提供的 `X-Real-IP`；若另接可信入口代理，应按实际网络限制可信来源。将 OIDC 回调配置为用户实际访问的前端地址加 `/oauth`。

## 前端品牌配置

在项目根目录的 `config/brand.ts` 中修改应用名称、Logo、favicon 和品牌色。图片放在 `public/` 下，配置使用站点根路径，例如 `/branding/logo.svg`。其他前端配置也放在 `config/` 下，并通过 `config/index.ts` 统一导出。修改配置后需要重新构建；更换品牌色时请检查深浅色模式下的对比度。

`branding.primary` 分别控制浅色和深色模式的主色及文字色；默认主色从 `branding.color` 派生，换色后应检查两种模式的文字对比度。`branding.header` 可控制顶部 Logo 和名称的显示、Logo 尺寸及适配方式，适合横版或方形 Logo。代码编辑器的浅色和深色 Monaco 主题位于 `config/editor.ts`。

`config/layout.ts` 可调整侧栏宽度和全局圆角；`config/editor.ts` 中的 `editorOptions` 可调整编辑器字体、字号、自动换行和小地图。保留现有默认值时界面表现不变。

## 现有发布流程与合并迁移

- Push 到 `main`：触发 Dev CI，使用 `Dockerfile.dev` 构建并部署开发环境。
- Push 匹配 `v*.*.*` 的 tag：触发 Prod CI，使用 `Dockerfile.prod` 构建并部署生产环境。
- 两个工作流均保留 `workflow_dispatch` 手动触发。

现有组织发布流程及其 `Dockerfile.dev`、`Dockerfile.prod`、`nginx.conf`、`nginx.prod.conf` 暂保留。前端源码迁入合并仓根目录下的 `frontend/`，使用通用 `Dockerfile` 和 `nginx.conf.template`，不要带入这四个旧部署文件。`frontend/` 是源码目录，不是浏览器访问前缀。

工作流和 Dependabot 统一放在合并仓根目录：前端构建上下文设为 `frontend/`，Dependabot 的 `npm` 更新目录设为 `/frontend`，`gomod` 仍使用 `/`，按前后端路径分别触发构建。内部发布交由有权限的工作流处理，不作为外部贡献者构建的前提。
