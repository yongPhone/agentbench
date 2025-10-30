package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/yongPhone/agentbench/core"
	"github.com/yongPhone/agentbench/reporters"
	"github.com/yongPhone/agentbench/runner"
	"github.com/yongPhone/agentbench/scorers/builtin"
)

func simpleAgent(ctx context.Context, input string) (string, error) {
	return "Result: " + input, nil
}

func main() {
	agent := core.NewAgent(simpleAgent)

	// 创建测试套件
	suite := core.NewTestSuite[string, string]("Reporter Example")
	suite.AddTestCase(&core.TestCase[string, string]{
		Name:   "Test A",
		Input:  "test data A",
		Scorer: builtin.WrapContainsScorer[string, string](builtin.NewContainsScorer([]string{"Result"}, false)),
	})
	suite.AddTestCase(&core.TestCase[string, string]{
		Name:   "Test B",
		Input:  "test data B",
		Scorer: builtin.WrapLengthScorer[string, string](builtin.NewLengthScorer(10, 100)),
	})
	suite.AddTestCase(&core.TestCase[string, string]{
		Name:   "Test C",
		Input:  "test data C",
		Scorer: builtin.WrapExactMatchScorer[string, string](builtin.NewExactMatchScorer("Result: test data C")),
	})

	// 运行测试
	benchmarkRunner := runner.NewBenchmarkRunner(agent, nil)
	results := benchmarkRunner.Run(context.Background(), suite)

	// 生成多种格式的报告
	report := reporters.CreateBenchmarkReport("Reporter Example", results)

	// 1. 文本报告
	fmt.Println("========== TEXT REPORT ==========")
	textReporter := reporters.NewTextReporter[string]()
	textOutput, err := textReporter.Generate(report)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(textOutput)

	// 2. JSON 报告
	fmt.Println("\n========== JSON REPORT ==========")
	jsonReporter := reporters.NewJSONReporter[string](true)
	jsonOutput, err := jsonReporter.Generate(report)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(jsonOutput)

	// 3. Markdown 报告
	fmt.Println("\n========== MARKDOWN REPORT ==========")
	markdownReporter := reporters.NewMarkdownReporter[string]()
	markdownOutput, err := markdownReporter.Generate(report)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(markdownOutput)

	// 4. HTML 报告（保存到文件）
	htmlReporter := reporters.NewHTMLReporter[string]()
	htmlOutput, err := htmlReporter.Generate(report)
	if err != nil {
		log.Fatal(err)
	}

	err = os.WriteFile("report.html", []byte(htmlOutput), 0644)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("\n📄 HTML report saved to report.html")
}

