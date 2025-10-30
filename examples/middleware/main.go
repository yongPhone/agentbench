package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/yongPhone/agentbench/core"
	"github.com/yongPhone/agentbench/reporters"
	"github.com/yongPhone/agentbench/runner"
	"github.com/yongPhone/agentbench/scorers/builtin"
)

// 模拟可能失败的 Agent
func unreliableAgent(ctx context.Context, input string) (string, error) {
	// 模拟 50% 的失败率
	if len(input)%2 == 0 {
		return "", fmt.Errorf("simulated error")
	}
	return "Success: " + input, nil
}

func main() {
	agent := core.NewAgent(unreliableAgent)

	// 创建测试套件
	suite := core.NewTestSuite[string, string]("Middleware Example")
	suite.AddTestCase(&core.TestCase[string, string]{
		Name:   "Test 1",
		Input:  "a",
		Scorer: builtin.WrapContainsScorer[string, string](builtin.NewContainsScorer([]string{"Success"}, false)),
	})
	suite.AddTestCase(&core.TestCase[string, string]{
		Name:   "Test 2",
		Input:  "ab", // 会失败
		Scorer: builtin.WrapContainsScorer[string, string](builtin.NewContainsScorer([]string{"Success"}, false)),
	})
	suite.AddTestCase(&core.TestCase[string, string]{
		Name:   "Test 3",
		Input:  "abc",
		Scorer: builtin.WrapContainsScorer[string, string](builtin.NewContainsScorer([]string{"Success"}, false)),
	})

	// 创建运行器
	benchmarkRunner := runner.NewBenchmarkRunner(agent, nil)

	// 添加日志中间件
	loggingMiddleware := &runner.LoggingMiddleware[string, string]{
		Logger: func(level string, format string, args ...interface{}) {
			fmt.Printf("[%s] %s\n", level, fmt.Sprintf(format, args...))
		},
	}
	benchmarkRunner.UseMiddleware(loggingMiddleware)

	// 添加重试中间件
	retryMiddleware := &runner.RetryMiddleware[string, string]{
		MaxAttempts: 3,
		Delay:       100 * time.Millisecond,
		ShouldRetry: func(err error) bool {
			return true // 总是重试
		},
	}
	benchmarkRunner.UseMiddleware(retryMiddleware)

	// 添加指标收集中间件
	metricsMiddleware := &runner.MetricsMiddleware[string, string]{
		OnComplete: func(duration time.Duration, err error) {
			if err != nil {
				fmt.Printf("⏱️  Call completed in %v with error: %v\n", duration, err)
			} else {
				fmt.Printf("⏱️  Call completed successfully in %v\n", duration)
			}
		},
	}
	benchmarkRunner.UseMiddleware(metricsMiddleware)

	// 运行测试
	results := benchmarkRunner.Run(context.Background(), suite)

	// 生成报告
	textReporter := reporters.NewTextReporter[string]()
	report := reporters.CreateBenchmarkReport("Middleware Example", results)
	output, err := textReporter.Generate(report)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("\n" + output)
}

