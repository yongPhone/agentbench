package main

import (
	"context"
	"fmt"
	"log"

	"github.com/yongPhone/agentbench/core"
	"github.com/yongPhone/agentbench/reporters"
	"github.com/yongPhone/agentbench/runner"
	"github.com/yongPhone/agentbench/scorers/builtin"
)

// 定义一个简单的 Agent
func simpleAgent(ctx context.Context, input string) (string, error) {
	return "Hello, " + input + "!", nil
}

func main() {
	// 创建 Agent
	agent := core.NewAgent(simpleAgent)

	// 创建评分器注册表
	registry := core.NewScorerRegistry[string, string]()
	builtin.RegisterAll(registry)

	// 创建测试套件
	suite := core.NewTestSuite[string, string]("Basic Example")

	// 添加测试用例
	suite.AddTestCase(&core.TestCase[string, string]{
		Name:   "Test Greeting",
		Input:  "World",
		Scorer: builtin.WrapContainsScorer[string, string](builtin.NewContainsScorer([]string{"Hello"}, false)),
	})

	suite.AddTestCase(&core.TestCase[string, string]{
		Name:   "Test Name",
		Input:  "AgentBench",
		Scorer: builtin.WrapContainsScorer[string, string](builtin.NewContainsScorer([]string{"AgentBench"}, false)),
	})

	// 创建运行器
	benchmarkRunner := runner.NewBenchmarkRunner(agent, nil)

	// 运行测试
	results := benchmarkRunner.Run(context.Background(), suite)

	// 生成文本报告
	textReporter := reporters.NewTextReporter[string]()
	report := reporters.CreateBenchmarkReport("Basic Example", results)
	output, err := textReporter.Generate(report)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(output)
}
