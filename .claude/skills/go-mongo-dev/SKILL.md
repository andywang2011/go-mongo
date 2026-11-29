---
name: go-mongo-dev
description: >-
  Modify, extend, or fix the go-mongo library (mongo-driver wrapper: URI, pool,
  read preference, TLS). Use when the user asks to change go-mongo itself or a
  defect is found while using it. Not for writing demo repository code.
---

# go-mongo 库开发

事实以 [CLAUDE.md](../../../CLAUDE.md) 为单一事实源；通用规范见 [docs/GO_LIBS.md](../../../../docs/GO_LIBS.md)。

## Hard rules

- `Client` 接口方法集变更 = 破坏性 → CHANGELOG + major。
- 无 viper / env / Fatal / 单例；TLS 优先；连接串密码禁入日志/错误。
- 提醒人打 tag；不碰应用侧 go.mod。

## 流程

1. 读 [doc.go](../../../doc.go) + `go doc .`。
2. 实现 + 测试（构造成败、URI 边界 srv/副本集/读偏好、幂等 Close）。
3. 同步 doc.go / example_test.go / CHANGELOG.md。
4. `go build ./... && go test ./...`。
5. 提醒打 tag。

## Done checklist

- [ ] 接口与 URI 组装行为有测试覆盖
- [ ] 无敏感信息进日志
- [ ] CHANGELOG / example 已同步；已提醒打 tag
