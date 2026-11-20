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
| `/login` | 登录页 |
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

MCP 客户端使用当前站点的 `/mcp` 地址；开发代理会将其转发给后端。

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

默认在 http://localhost:5173 启动，API 代理默认指向 http://localhost:8080。

### 构建生产版本

```bash
pnpm build
```

产物位于 `build/client`，可由 Nginx 等静态服务器托管，并将页面路由回退到 `index.html`。

### 代码格式化

```bash
pnpm format
```

### 类型检查

```bash
pnpm typecheck
```

## 环境变量配置

创建 `.env.development` 或 `.env.production` 文件：

| 变量名 | 说明 | 示例 |
|--------|------|------|
| `VITE_API_URL` | 后端 API 地址前缀 | `/api` |

OIDC 的 authority、Client ID 和回调地址在运行时从后端 `GET /login/config` 获取，无需在前端构建时配置。后端配置的回调地址需与当前前端环境匹配。

### 开发环境示例 `.env.development`

```env
VITE_API_URL=/api
```

### 生产环境示例 `.env.production`

```env
VITE_API_URL=https://config-api.example.com
```

> `VITE_` 环境变量会暴露给浏览器，勿用于保存生产密钥。本地 `.env.development` 不应提交。

## 前端品牌配置

在项目根目录的 `config/brand.ts` 中修改应用名称、Logo、favicon 和品牌色。图片放在 `public/` 下，配置使用站点根路径，例如 `/branding/logo.svg`。其他前端配置也放在 `config/` 下，并通过 `config/index.ts` 统一导出。修改配置后需要重新构建；更换品牌色时请检查深浅色模式下的对比度。

`branding.primary` 分别控制浅色和深色模式的主色及文字色；默认主色从 `branding.color` 派生，换色后应检查两种模式的文字对比度。`branding.header` 可控制顶部 Logo 和名称的显示、Logo 尺寸及适配方式，适合横版或方形 Logo。代码编辑器的浅色和深色 Monaco 主题位于 `config/editor.ts`。

`config/layout.ts` 可调整侧栏宽度和全局圆角；`config/editor.ts` 中的 `editorOptions` 可调整编辑器字体、字号、自动换行和小地图。保留现有默认值时界面表现不变。
