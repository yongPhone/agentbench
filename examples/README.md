# AgentBench 示例

本目录包含了 AgentBench 框架的各种使用示例。

## 示例列表

### 1. Basic（基础示例）

演示最简单的 Agent 测试用例。

```bash
cd basic
go run main.go
```

**学习内容：**
- 如何创建 Agent
- 如何创建测试套件
- 如何添加测试用例
- 如何运行测试和生成报告

### 2. Middleware（中间件示例）

演示如何使用中间件增强 Agent 功能。

```bash
cd middleware
go run main.go
```

**学习内容：**
- 日志中间件
- 重试中间件
- 指标收集中间件
- 中间件链的执行顺序

### 3. Lifecycle（生命周期示例）

演示测试生命周期钩子的使用。

```bash
cd lifecycle
go run main.go
```

**学习内容：**
- BeforeAll / AfterAll 钩子
- BeforeEach / AfterEach 钩子
- OnTestSuccess / OnTestFailure 钩子

### 4. Reporters（报告生成示例）

演示如何生成多种格式的测试报告。

```bash
cd reporters
go run main.go
```

**学习内容：**
- 文本报告
- JSON 报告
- Markdown 报告
- HTML 报告

## 运行所有示例

你可以使用以下脚本运行所有示例：

```bash
for dir in basic middleware lifecycle reporters; do
    echo "Running $dir example..."
    cd $dir && go run main.go && cd ..
    echo ""
done
```

## 创建自己的示例

1. 创建新目录
2. 复制 `basic/main.go` 作为模板
3. 根据需要修改代码
4. 运行 `go run main.go`

## 更多资源

- [完整文档](../README.md)
- [API 文档](https://pkg.go.dev/github.com/yongPhone/agentbench)
- [贡献指南](../CONTRIBUTING.md)

