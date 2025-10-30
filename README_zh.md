# AgentBench

<div align="center">

一个灵活、可扩展的 Golang AI Agent 测试框架

[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)](https://go.dev/)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

[English](README.md) | [中文](README_zh.md)

</div>

## 特性

- 🎯 **泛型支持** - 基于 Go 1.18+ 泛型的类型安全操作
- ⚡ **并发测试** - 支持并行执行测试用例
- 📊 **多格式报告** - 支持文本、JSON、Markdown、HTML 输出
- 🔧 **中间件系统** - 日志、重试、超时、指标收集
- 🔌 **插件架构** - 可扩展的插件系统
- 📦 **数据集管理** - 从 JSON、CSV 等格式加载测试数据

## 安装

```bash
go get github.com/yongPhone/agentbench
```

## 快速开始

```go
package main

import (
    "context"
    "fmt"
    "github.com/yongPhone/agentbench/core"
    "github.com/yongPhone/agentbench/reporters"
    "github.com/yongPhone/agentbench/runner"
    "github.com/yongPhone/agentbench/scorers/builtin"
)

func myAgent(ctx context.Context, input string) (string, error) {
    return "Hello, " + input, nil
}

func main() {
    agent := core.NewAgent(myAgent)
    suite := core.NewTestSuite[string, string]("Example")
    
    suite.AddTestCase(&core.TestCase[string, string]{
        Name:   "Test 1",
        Input:  "World",
        Scorer: builtin.WrapContainsScorer[string, string](
            builtin.NewContainsScorer([]string{"Hello"}, false)),
    })
    
    runner := runner.NewBenchmarkRunner(agent, nil)
    results := runner.Run(context.Background(), suite)
    
    report := reporters.CreateBenchmarkReport("Example", results)
    output, _ := reporters.NewTextReporter[string]().Generate(report)
    fmt.Println(output)
}
```

## 示例

查看 [examples](examples/) 目录了解更多使用方式。

## 贡献

欢迎贡献！请遵循以下步骤：

1. Fork 本仓库
2. 创建特性分支 (`git checkout -b feature/amazing-feature`)
3. 提交更改 (`git commit -m 'feat: add amazing feature'`)
4. 推送到分支 (`git push origin feature/amazing-feature`)
5. 创建 Pull Request

**提交规范**：使用 [Conventional Commits](https://www.conventionalcommits.org/) 格式：
- `feat:` - 新功能
- `fix:` - Bug 修复
- `docs:` - 文档更新
- `refactor:` - 代码重构

## 许可证

[MIT License](LICENSE)

---

<div align="center">
Made with ❤️ by AgentBench Contributors
</div>
