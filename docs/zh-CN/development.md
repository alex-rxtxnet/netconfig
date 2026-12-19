# 发展

## 堆

后端使用 Go、GORM、SQLite 和 go-git。Web UI 使用 React、TypeScript、Vite 和 shadcn/ui。设备驱动程序是声明性 YAML 配置文件，而不是自定义 Python 或 Expect 程序。

## 后端检查

```bash
go mod download
go test ./... -count=1
go test -race ./... -count=1
go vet ./...
go build ./cmd/netconfigd
```

测试必须仅使用承诺的装置。不要提交真实凭证、主密钥、生产数据库、清单或收集的快照。

## Web UI 检查

```bash
npm ci --prefix web
npm test --prefix web
npm run build --prefix web
```

五个区域设置文件必须具有相同的键路径和插值占位符。每种语言的文档都有相同的七个文件。相对链接和翻译的标题锚点经过验证。

## 添加设备系列

首先在 **配置文件** 下复制配置文件。调整提示模式、设置命令、启用行为和命令。为无法在一次请求中返回长输出的设备设置 `commands_per_session`、延迟和最大会话数。添加易失性或敏感值的替换，并仅在需要表视图时配置解析。

针对真实的隔离设备进行测试。成功的通用 SSH 测试并不能证明供应商配置文件有效。保留原始输出并为解析器添加代表性的清理装置。

## 贡献工作流程

在测试中使用重点更改。提交前运行所有检查。确保公共文档不含内部地址、凭据和部署元数据。请参阅[轮询配置文件](profiles.md) 和[配置](configuration.md)。
