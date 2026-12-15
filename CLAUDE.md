# go-i18n AI 开发上下文

> 单一事实源（中文）。`AGENTS.md` 是指向本文件的符号链接。
> monorepo 规则见 [../AGENTS.md](../AGENTS.md)；建库/发布规范见 [../docs/GO_LIBS.md](../docs/GO_LIBS.md)；职责索引见 [../GO_MODULES.md](../GO_MODULES.md)。

## 定位

- 独立 module `github.com/andywang2011/go-i18n`：基于 nicksnyder/go-i18n 的 JSON 文案加载引擎。
- 不依赖其他 go-*；消费方：go-app-kit（errcode 消息）、demo API（`i18n.dir` / `Language` header 回退 `default_lang`）。
- 版本以 `git tag` / CHANGELOG 为准。

## Commands

```bash
go build ./... && go test ./...
go doc .
```

## API 概览（详见 doc.go / README）

| 入口 | 说明 |
|---|---|
| `NewEngine(cfg Config) (*Engine, error)` | 加载 `i18n.dir` 下 JSON 文案；调用方注入 Config |
| `engine.go` | 翻译查找（locale → fallback） |

- 子包 `locale`：context 语言 tag + Accept-Language 解析（原 go-app-kit/locale，仅标准库）。

## 设计约束（doc.go 为事实源）

- 调用方注入 `Config`（dir/default_lang）；无 viper / 不读环境变量 / 无 `Fatal` / 无包级单例。
- 文案文件归调用方维护；库不做热加载（监听在 go-nacos，职责分离）。

## 改库规则

- 公共 API / fallback 查找语义变更 → CHANGELOG + 提醒人打 tag；破坏性 → major。
- 不碰应用侧 go.mod、不加 replace。
- 测试：临时目录写 JSON fixture，覆盖缺失 key/语言回退/坏文件格式。
- README 仅四段；Quick start 与 `example_test.go` 逐字一致；导出标识符英文 godoc。

## 文档索引

[doc.go](doc.go) · [README.md](README.md) · [CHANGELOG.md](CHANGELOG.md) · example_test.go · [../docs/GO_LIBS.md](../docs/GO_LIBS.md)
