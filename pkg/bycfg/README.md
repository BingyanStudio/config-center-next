# Bycfg

`bycfg` 通过 gRPC 读取和订阅配置。安装：

```sh
go get github.com/BingyanStudio/config-center-next/pkg/bycfg@main
```

## 快速开始

```go
var (
    someGlobalState   string
    muSomeGlobalState sync.RWMutex
)

type Config struct {
    DSN       string `json:"dsn"`
    SomeState string `json:"some_state"`
}

// 初始化与配置中心的 gRPC 连接（使用 New 前必须先调用）
bycfg.Init("CONFIG_CENTER_NEXT_GRPC")

// 使用默认参数
cfg, _ := bycfg.New[Config](os.Getenv("APP_NAME"), "config.json", nil)

// 使用自定义参数
cfgCustom, _ := bycfg.New(os.Getenv("APP_NAME"), "config.json", &bycfg.BycfgParams[Config]{
    // 配置变更后是否需要重启应用。返回 true 时 SDK 会请求配置中心重启关联的 k8s Deployment
    NeedRestart: func(oldValue, newValue Config) bool {
        return oldValue.DSN != newValue.DSN
    },

    // NeedRestart 返回 false 时调用，处理无需重启即可生效的配置项变动
    ReloadCallback: func(newValue Config) error {
        muSomeGlobalState.Lock()
        someGlobalState = newValue.SomeState
        muSomeGlobalState.Unlock()
        return nil
    },

    // 注入 Logger（实现 bycfg.BycfgLogger 接口；*slog.Logger 即满足）
    Logger: slog.Default(),
})

// 读取当前配置
fmt.Printf("%+v\n", cfg.Get())

// 主动拉取一次最新配置
cfg.Reload()

// 启动热更新（基于 gRPC server stream，断线自动重连）
ctx, cancel := context.WithCancel(context.Background())
cfg.Watch(ctx)

// 停止热更新
cancel()
```

其中 `CONFIG_CENTER_NEXT_GRPC` 应该被替换成配置中心 gRPC 服务的地址，如 `config-center-next:50051`。`APP_NAME` 为应用名。

## 本地模式

本地调试时无需连接配置中心，可使用 `NewLocal` 直接从本地文件读取配置：

```go
// 无需 bycfg.Init，直接从文件路径读取
cfg, _ := bycfg.NewLocal[Config]("config.yaml", nil)

// 读取当前配置（与远程模式一致）
fmt.Printf("%+v\n", cfg.Get())
```

此时 `Reload()`，`Watch()` 等功能不可用。

## 热重载行为

SDK 提供两种获取配置变更的方式：`Reload()` 同步拉取一次最新配置，`Watch(ctx)` 通过 gRPC server stream 持续监听。两者获取到的新值都交由统一的 apply 流程处理，根据 `NeedRestart` 决策重启应用或调用 `ReloadCallback` 进行热更新。

### apply

新值到达后按以下流程处理：

1. 比对当前配置与新配置，调用 `NeedRestart(oldValue, newValue)` 决策：
    - 返回 `true`：SDK 请求配置中心重启关联的 k8s Deployment。此路径不会调用 `ReloadCallback`，也不会更新本地配置值。
    - 返回 `false`：进入热更新路径。
2. 调用 `ReloadCallback(newValue)`；若回调 panic 或返回错误，本地配置保持旧值。
3. 仅当回调成功返回时，本地配置才更新为新值。

```mermaid
flowchart TD
    A["收到新配置 newValue"] --> B{"NeedRestart<br/>(oldValue, newValue)?"}
    B -- true --> C["请求配置中心重启<br/>关联的 k8s Deployment"]
    C --> D["结束<br/>不调用回调 · 本地值不变"]
    B -- false --> E["调用 ReloadCallback(newValue)"]
    E --> F{"回调结果"}
    F -- panic 或返回 error --> G["本地保持旧值 · 返回 error"]
    F -- 成功 --> H["更新本地配置为 newValue"]
```

默认行为：
- 未设置 `NeedRestart` 时，默认通过 `reflect.DeepEqual` 比对新旧值，不一致即返回 `true`。
- 未设置 `ReloadCallback` 时，默认回调直接返回 `nil`。
- 未设置 `Logger` 时，使用丢弃所有日志的空实现。

### Reload

`Reload()` 向配置中心主动拉取一次当前配置，并交给 apply 处理。拉取失败或 apply 返回的错误均以返回值交由调用方处理，出错时本地配置保持不变。

本地模式下不可用，返回 `reload not supported in local mode` 错误。

### Watch

`Watch(ctx)` 启动一个 goroutine，通过 gRPC server stream 监听配置变更：
- 连接建立后服务端首先推送一次当前配置快照，随后推送增量变更事件。
- 收到 `Deleted` 事件时仅记录日志，不触发 `apply`。
- 配置值解析失败或 `apply` 返回错误时仅记录日志，不影响后续监听。
- 流断开后以 5 秒退避自动重连，直到 `ctx` 被取消。

本地模式下不可用，打印 `watch not supported in local mode` 日志后直接返回。
