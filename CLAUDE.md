# go-mongo AI 开发上下文

> 单一事实源（中文）。`AGENTS.md` 是指向本文件的符号链接。
> monorepo 规则见 [../AGENTS.md](../AGENTS.md)；建库/发布规范见 [../docs/GO_LIBS.md](../docs/GO_LIBS.md)；职责索引见 [../GO_MODULES.md](../GO_MODULES.md)。

## 定位

- 独立 module `github.com/andywang2011/go-mongo`：官方 mongo-driver 薄封装。
- 不依赖其他 go-*；消费方：demo API 可选依赖（mongodb 未配置 → nil）。
- 版本以 `git tag` / CHANGELOG 为准。

## Commands

```bash
go build ./... && go test ./...
go doc .
```

## API 概览（详见 doc.go / README）

| 入口 | 说明 |
|---|---|
| `New(ctx, cfg Config) (Client, error)` | 单机 / 副本集 / `mongodb+srv`；连接池参数在 Config |
| `Client` 接口（client_iface.go） | 便于 mock |
| `uri.go` / `options.go` | URI 组装、读偏好 |

约定：`New` 一次进程内共享，`Close` 退出。

## 设计约束（doc.go 为事实源）

- 调用方注入 `Config`；无 viper / 不读环境变量 / 无 `log.Fatal` / 无包级单例。
- Secure defaults：带凭据连非回环主机必须 TLS（`TLSEnable` 无 CA 时用系统根证书；`mongodb+srv` 默认 TLS；否则需 `AllowInsecure`）；连接串密码禁入日志/错误（`String`/`GoString`/`LogValue`/`RedactedURI`）。

## 改库规则

- 公共 API 破坏性变更（Client 接口方法集）→ CHANGELOG + major；行为变更 → CHANGELOG + 提醒人打 tag；不碰应用侧 go.mod、不加 replace。
- 测试：构造成败、URI 边界（srv/副本集/读偏好）、幂等 Close；`v2_test.go` 覆盖 driver v2 行为。
- README 仅四段；Quick start 与 `example_test.go` 逐字一致；导出标识符英文 godoc。

## 文档索引

[doc.go](doc.go) · [README.md](README.md) · [CHANGELOG.md](CHANGELOG.md) · example_test.go · [../docs/GO_LIBS.md](../docs/GO_LIBS.md)
