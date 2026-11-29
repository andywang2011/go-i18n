---
name: go-i18n-dev
description: >-
  Modify, extend, or fix the go-i18n library (JSON bundle loader with locale
  fallback). Use when the user asks to change go-i18n itself or a defect is
  found. Not for adding app translation files or errcode message work.
---

# go-i18n 库开发

事实以 [CLAUDE.md](../../../CLAUDE.md) 为单一事实源；通用规范见 [docs/GO_LIBS.md](../../../../docs/GO_LIBS.md)。

## Hard rules

- fallback 查找语义（locale → default_lang → key 原样）是 go-app-kit errcode 的依赖契约，变更 = 破坏性 → CHANGELOG + major。
- 不做热加载/文件监听（职责在 go-nacos）；无 viper/env/Fatal/单例。
- 提醒人打 tag；不碰应用侧 go.mod。

## 流程

1. 读 [doc.go](../../../doc.go) + `go doc .`。
2. 实现 + 测试（临时目录 fixture：缺失 key/回退/坏 JSON）。
3. 同步 doc.go / example_test.go / CHANGELOG.md。
4. `go build ./... && go test ./...`。
5. 提醒打 tag。

## Done checklist

- [ ] 回退语义变更已标注并评估 kit 影响
- [ ] CHANGELOG / example 已同步；已提醒打 tag
