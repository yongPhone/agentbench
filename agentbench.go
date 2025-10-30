package agentbench

// 为了向后兼容，导出主要的核心类型和函数

import (
	"github.com/yongPhone/agentbench/core"
	"github.com/yongPhone/agentbench/reporters"
	"github.com/yongPhone/agentbench/runner"
	"github.com/yongPhone/agentbench/scorers/builtin"
)

// ============================================================================
// 核心类型导出（非泛型）
// ============================================================================

type (
	// 非泛型类型别名
	Score          = core.Score
	ScorerConfig   = core.ScorerConfig
	TestConfig     = core.TestConfig
	TestCaseConfig = core.TestCaseConfig

	// Benchmark 类型
	BenchmarkOptions = runner.BenchmarkOptions
	Fixture          = runner.Fixture
	FixtureManager   = runner.FixtureManager

	// Reporter 类型
	Statistics = reporters.Statistics

	// 内置 Scorer 类型
	ExactMatchScorer = builtin.ExactMatchScorer
	ContainsScorer   = builtin.ContainsScorer
	LengthScorer     = builtin.LengthScorer
	JSONValidScorer  = builtin.JSONValidScorer
)

// 注意：Go 1.21 不支持泛型类型别名
// 请直接使用子包中的泛型类型：
//   - core.Agent[Input, Output]
//   - core.Scorer[Input, Output]
//   - core.TestCase[Input, Output]
//   - runner.BenchmarkRunner[Input, Output]
//   等等

// ============================================================================
// 非泛型函数导出
// ============================================================================

var (
	// Benchmark 相关
	DefaultBenchmarkOptions = runner.DefaultBenchmarkOptions
	NewFixtureManager       = runner.NewFixtureManager

	// 内置 Scorer
	NewExactMatchScorer = builtin.NewExactMatchScorer
	NewContainsScorer   = builtin.NewContainsScorer
	NewLengthScorer     = builtin.NewLengthScorer
	NewJSONValidScorer  = builtin.NewJSONValidScorer
)

// ============================================================================
// 泛型函数包装（用户需要显式指定类型参数）
// ============================================================================

// 注意：由于 Go 1.21 的限制，泛型函数不能直接导出为变量
// 请直接使用子包中的函数：
//
// Agent 相关:
//   core.NewAgent[Input, Output](fn)
//
// Scorer 相关:
//   core.NewScorerRegistry[Input, Output]()
//   core.NewCompositeScorer[Input, Output](scorers, weights)
//
// TestCase 相关:
//   core.NewTestSuite[Input, Output](name)
//   core.LoadTestSuiteFromJSON[Input, Output](data, registry)
//
// Benchmark 相关:
//   runner.NewBenchmarkRunner[Input, Output](agent, options)
//
// Lifecycle 相关:
//   runner.NewLifecycleHooks[Input, Output]()
//
// Middleware 相关:
//   runner.NewMiddlewareChain[Input, Output]()
//
// Reporter 相关:
//   reporters.CreateBenchmarkReport[Output](name, results)
//   reporters.NewTextReporter[Output]()
//   reporters.NewJSONReporter[Output](pretty)
//   reporters.NewMarkdownReporter[Output]()
//   reporters.NewHTMLReporter[Output]()
//
// Plugin 相关:
//   plugins.NewPluginManager[Input, Output]()
//
// Dataset 相关:
//   dataset.NewJSONLoader[Input, Output](path, registry)
//   dataset.NewCSVLoader[Input, Output](config)
//   dataset.NewMemoryLoader[Input, Output](suite)
//   dataset.NewGeneratorLoader[Input, Output](config)
//
// 内置 Scorer 包装:
//   builtin.WrapExactMatchScorer[Input, Output](scorer)
//   builtin.WrapContainsScorer[Input, Output](scorer)
//   builtin.WrapLengthScorer[Input, Output](scorer)
//   builtin.WrapJSONValidScorer[Input, Output](scorer)
//   builtin.RegisterAll[Input, Output](registry)

