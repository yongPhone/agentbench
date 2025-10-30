# AgentBench

<div align="center">

A flexible and extensible Golang testing framework for AI Agents

[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)](https://go.dev/)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

[English](README.md) | [中文](README_zh.md)

</div>

## Features

- 🎯 **Generic Support** - Type-safe operations with Go 1.18+ generics
- ⚡ **Concurrent Testing** - Execute test cases in parallel
- 📊 **Multi-format Reports** - Text, JSON, Markdown, and HTML output
- 🔧 **Middleware System** - Logging, retry, timeout, and metrics
- 🔌 **Plugin Architecture** - Extensible plugin system
- 📦 **Dataset Management** - Load tests from JSON, CSV, and more

## Installation

```bash
go get github.com/yongPhone/agentbench
```

## Quick Start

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

## Examples

Check out the [examples](examples/) directory for more usage patterns.

## Contributing

We welcome contributions! Please:

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'feat: add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

**Commit Convention**: Use [Conventional Commits](https://www.conventionalcommits.org/) format:
- `feat:` - New feature
- `fix:` - Bug fix
- `docs:` - Documentation
- `refactor:` - Code refactoring

## License

[MIT License](LICENSE)

---

<div align="center">
Made with ❤️ by AgentBench Contributors
</div>
