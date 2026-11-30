# Config Center Next

Config Center Next 是一个面向 Kubernetes 集群的轻量级集中配置管理服务。管理员可以在 Web 控制台里管理应用配置、切换当前版本，并通过 JSON Schema 校验配置格式。业务服务可以通过 HTTP 读取当前配置，也可以接入 Go SDK 订阅变更。

后端基于 Go 和 PostgreSQL 构建，前端已随镜像打包并由同一服务托管，无需单独部署 Node.js 服务。

## Features

- 轻量部署：一个镜像同时提供 Web 控制台和配置服务。
- 集中管理：集中维护各个应用的配置，不必再管理零散的配置文件。
- 版本控制：可以复制已有版本，在新版本中准备改动，以实现配置的原子化更新。
- Schema 校验：可以为 JSON、YAML 和 TOML 对象绑定 JSON Schema，在保存配置时检查字段类型和必填项。
- Go SDK：支持类型化读取和订阅配置，可按需在进程内热更新，或请求重启关联的 Kubernetes Deployment。
- MCP 接入：让你的 Agent 帮你修改配置。

## Screenshots

![应用总览](assets/console-overview.png)

![版本配置列表](assets/configuration-version.png)

![配置编辑器](assets/configuration-editor.png)

## Deploy

使用 [GHCR 发布的公开镜像](https://github.com/BingyanStudio/config-center-next/pkgs/container/config-center-next) 部署到 Kubernetes 集群。

### 依赖

- PostgreSQL：支持的版本以 [pgx 的版本支持说明](https://github.com/jackc/pgx#supported-go-and-postgresql-versions) 为准。
- OIDC 提供方：需要支持授权码流程和 PKCE。具体见 [OIDC 设置](#oidc-设置)。

### 端口

- `8080/TCP`：Web 控制台，API 端点，MCP 等。由于 `/client` 端点使用 IP 鉴权，只放行源 IP 是私有 IP 段的请求，需要正确设置 X-Real-IP 头。
- `50051/TCP`：gRPC 服务，供应用获取配置、订阅配置修改事件或重启自身使用。未设置鉴权机制，应限制只允许集群内部访问。

### Kubernetes 集群配置

如需使用重启应用功能，配置中心 Pod 的 ServiceAccount 需要拥有对目标命名空间内指定 Deployment 的 `patch` 权限。

### OIDC 设置

在身份提供方注册一个使用 Client Secret 的 Web 客户端，启用 PKCE，允许 `openid` 和 `profile` scope。将浏览器实际访问的控制台 `/oauth` 地址注册为回调 URL，例如 `https://config-center.example.com/oauth`。

所有通过 OIDC 登录的用户都可以访问管理 API，如需访问限制需在身份提供方配置。

### 环境变量

| 环境变量 | 必填 | 用途 |
| --- | --- | --- |
| `DSN` | 是 | PostgreSQL 连接串 |
| `OIDC_ISSUER` | 是 | 身份提供方的 Issuer URL |
| `OIDC_ID` | 是 | OIDC Client ID |
| `OIDC_SECRET` | 是 | OIDC Client Secret |
| `OIDC_REDIRECT_URL` | 是 | 与身份提供方注册的回调一致 |
| `JWT_SECRET` | 是 | 用于签发登录 JWT 的密钥 |
| `ENABLE_MCP` | 否 | 启用 MCP 功能 |
| `DEBUG` | 否 | 开启调试模式 |

## 读取配置

### HTTP

应用通过配置中心的 Kubernetes Service 访问 HTTP 端口，只读取应用的**当前版本**。

| 请求 | 返回内容 |
| --- | --- |
| `GET /client/{app_name}` | 当前版本的全部配置，JSON 响应的 `data` 为数组。 |
| `GET /client/{app_name}/{config_name}` | 单项配置，JSON 响应的 `data` 为配置对象。 |
| `GET /client/{app_name}/{config_name}/raw` | 配置原文（`text/plain`），不包裹 JSON，也不转换配置格式。 |

接口按来源 IP 控制访问，不需要 OIDC 登录或 JWT。详见 [OpenAPI](openapi.yaml)。

### gRPC

接口定义见 [Proto 文件](pkg/rpc/config_center.proto)。

### Go SDK

使用说明见 [Bycfg README](pkg/bycfg/README.md)。

## MCP

设置环境变量 `ENABLE_MCP`（存在即启用）后，使用支持 Streamable HTTP 的 MCP 客户端连接控制台同源的 `/mcp`，例如 `https://config-center.example.com/mcp`。在控制台的「MCP 管理」（`/keys`）创建 API Key，并配置请求头 `Authorization: Bearer <API_KEY>`。

## 许可证

[MIT](LICENSE)
