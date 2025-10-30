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

func simpleAgent(ctx context.Context, input string) (string, error) {
	return "Processed: " + input, nil
}

func main() {
	agent := core.NewAgent(simpleAgent)

	// 创建测试套件
	suite := core.NewTestSuite[string, string]("Lifecycle Example")
	suite.AddTestCase(&core.TestCase[string, string]{
		Name:   "Test 1",
		Input:  "data1",
		Scorer: builtin.WrapContainsScorer[string, string](builtin.NewContainsScorer([]string{"Processed"}, false)),
	})
	suite.AddTestCase(&core.TestCase[string, string]{
		Name:   "Test 2",
		Input:  "data2",
		Scorer: builtin.WrapContainsScorer[string, string](builtin.NewContainsScorer([]string{"Processed"}, false)),
	})

	// 创建运行器
	benchmarkRunner := runner.NewBenchmarkRunner(agent, nil)

	// 设置生命周期钩子
	hooks := runner.NewLifecycleHooks[string, string]()

	hooks.BeforeAll = func(ctx context.Context, suite *core.TestSuite[string, string]) error {
		fmt.Println("🚀 [BeforeAll] Initializing test suite:", suite.Name)
		return nil
	}

	hooks.AfterAll = func(ctx context.Context, suite *core.TestSuite[string, string], results []*core.TestResult[string]) error {
		fmt.Println("🏁 [AfterAll] Test suite completed")
		return nil
	}

	hooks.BeforeEach = func(ctx context.Context, tc *core.TestCase[string, string]) error {
		fmt.Printf("▶️  [BeforeEach] Starting test: %s\n", tc.Name)
		return nil
	}

	hooks.AfterEach = func(ctx context.Context, tc *core.TestCase[string, string], result *core.TestResult[string]) error {
		fmt.Printf("⏸️  [AfterEach] Finished test: %s\n", tc.Name)
		return nil
	}

	hooks.OnTestSuccess = func(ctx context.Context, tc *core.TestCase[string, string], result *core.TestResult[string]) error {
		fmt.Printf("✅ [OnTestSuccess] Test passed: %s\n", tc.Name)
		return nil
	}

	hooks.OnTestFailure = func(ctx context.Context, tc *core.TestCase[string, string], result *core.TestResult[string]) error {
		fmt.Printf("❌ [OnTestFailure] Test failed: %s\n", tc.Name)
		return nil
	}

	benchmarkRunner.SetLifecycleHooks(hooks)

	// 运行测试
	results := benchmarkRunner.Run(context.Background(), suite)

	// 生成报告
	textReporter := reporters.NewTextReporter[string]()
	report := reporters.CreateBenchmarkReport("Lifecycle Example", results)
	output, err := textReporter.Generate(report)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("\n" + output)
}

