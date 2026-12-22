# 开发

## 技术栈

后端使用 Go、GORM、SQLite 和 go-git。Web UI 使用 React、TypeScript、Vite 和 shadcn/ui。设备驱动程序是通过 Web UI 编辑的版本化轮询配置文件，而不是独立的 Python 或 Expect 程序。

## 后端检查

```bash
go mod download
go test ./... -count=1
go test -race ./... -count=1
go vet ./...
go build ./cmd/netconfigd
```

测试仅使用已提交的 fixture。请勿提供真实凭据、主密钥、生产数据库、设备清单或收集的快照。

## Web UI 检查

```bash
npm ci --prefix web
npm test --prefix web
npm run build --prefix web
```

五个区域设置文件必须具有相同的键路径和插值占位符。每种语言的文档都包含相同的十三个文件。系统会自动检查相对链接和翻译后的标题锚点。

## 添加设备系列

首先在 **Profiles** 中复制配置文件。配置提示符模式、初始会话命令和 enable 行为。对于无法在一次请求中返回长输出的设备，请设置 **Commands per session**、**Delay between sessions** 和 **Maximum sessions**。为易变或敏感值添加替换。仅在需要表格视图时配置输出解析。

请在真实的隔离设备上测试配置文件。成功的通用 SSH 测试并不能证明厂商配置文件有效。请保留原始输出，并为解析器添加具有代表性的脱敏 fixture。

## 贡献流程

请进行小型、有针对性且附带测试的更改。提交前运行所有检查。公共文档不得包含内部地址、凭据或部署元数据。

请参阅[轮询配置文件](getting-started/profiles.md)和[配置](configuration.md)。
