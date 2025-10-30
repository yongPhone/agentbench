package runner

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/yongPhone/agentbench/core"
)

// ============================================================================
// Benchmark 相关类型定义
// ============================================================================

// BenchmarkOptions 配置选项
type BenchmarkOptions struct {
	Concurrency    int           // 并发数
	Timeout        time.Duration // 全局超时
	FailFast       bool          // 遇到错误立即停止
	RetryAttempts  int           // 重试次数
	RetryDelay     time.Duration // 重试延迟
	ContinueOnFail bool          // 失败后继续执行
}

// BenchmarkRunner 测试运行器
type BenchmarkRunner[Input, Output any] struct {
	agent           core.Agent[Input, Output]
	options         *BenchmarkOptions
	middlewareChain *MiddlewareChain[Input, Output]
	lifecycleHooks  *LifecycleHooks[Input, Output]
	fixtureManager  *FixtureManager
}

// ============================================================================
// Benchmark 实现
// ============================================================================

// DefaultBenchmarkOptions 返回默认配置
func DefaultBenchmarkOptions() *BenchmarkOptions {
	return &BenchmarkOptions{
		Concurrency:    5,
		Timeout:        10 * time.Minute,
		FailFast:       false,
		RetryAttempts:  0,
		RetryDelay:     1 * time.Second,
		ContinueOnFail: true,
	}
}

// NewBenchmarkRunner 创建新的测试运行器
func NewBenchmarkRunner[Input, Output any](agent core.Agent[Input, Output], options *BenchmarkOptions) *BenchmarkRunner[Input, Output] {
	if options == nil {
		options = DefaultBenchmarkOptions()
	}
	return &BenchmarkRunner[Input, Output]{
		agent:           agent,
		options:         options,
		middlewareChain: NewMiddlewareChain[Input, Output](),
		lifecycleHooks:  NewLifecycleHooks[Input, Output](),
		fixtureManager:  NewFixtureManager(),
	}
}

// UseMiddleware 添加中间件
func (br *BenchmarkRunner[Input, Output]) UseMiddleware(middleware Middleware[Input, Output]) {
	br.middlewareChain.Use(middleware)
}

// SetLifecycleHooks 设置生命周期钩子
func (br *BenchmarkRunner[Input, Output]) SetLifecycleHooks(hooks *LifecycleHooks[Input, Output]) {
	br.lifecycleHooks = hooks
}

// RegisterFixture 注册夹具
func (br *BenchmarkRunner[Input, Output]) RegisterFixture(fixture Fixture) {
	br.fixtureManager.Register(fixture)
}

// RunTestCase 运行单个测试用例
func (br *BenchmarkRunner[Input, Output]) RunTestCase(ctx context.Context, tc *core.TestCase[Input, Output]) *core.TestResult[Output] {
	result := &core.TestResult[Output]{
		TestCase:  tc.Name,
		Timestamp: time.Now(),
	}

	// 执行 BeforeEach 钩子
	if err := br.lifecycleHooks.ExecuteBeforeEach(ctx, tc); err != nil {
		result.Error = fmt.Sprintf("BeforeEach hook error: %v", err)
		return result
	}

	startTime := time.Now()
	testCtx := ctx

	// 设置超时
	if tc.Timeout > 0 {
		var cancel context.CancelFunc
		testCtx, cancel = context.WithTimeout(ctx, tc.Timeout)
		defer cancel()
	}

	// 通过中间件链调用 Agent
	agentFunc := func(ctx context.Context, input Input) (Output, error) {
		return br.agent.Call(ctx, input)
	}

	output, err := br.middlewareChain.Execute(testCtx, tc.Input, agentFunc)
	result.Duration = time.Since(startTime)

	if err != nil {
		result.Error = err.Error()
		// 执行 OnTestFailure 钩子
		_ = br.lifecycleHooks.ExecuteOnTestFailure(ctx, tc, result)
		// 执行 AfterEach 钩子
		_ = br.lifecycleHooks.ExecuteAfterEach(ctx, tc, result)
		return result
	}

	result.Output = output

	// 评分
	if tc.Scorer != nil {
		score, err := tc.Scorer.Score(testCtx, tc.Input, output)
		if err != nil {
			result.Error = fmt.Sprintf("scoring error: %v", err)
			_ = br.lifecycleHooks.ExecuteOnTestFailure(ctx, tc, result)
		} else {
			result.Score = score
			if score.Value > 0 {
				_ = br.lifecycleHooks.ExecuteOnTestSuccess(ctx, tc, result)
			} else {
				_ = br.lifecycleHooks.ExecuteOnTestFailure(ctx, tc, result)
			}
		}
	}

	// 执行 AfterEach 钩子
	_ = br.lifecycleHooks.ExecuteAfterEach(ctx, tc, result)

	return result
}

// Run 运行测试套件
func (br *BenchmarkRunner[Input, Output]) Run(ctx context.Context, suite *core.TestSuite[Input, Output]) []*core.TestResult[Output] {
	// 设置夹具
	if err := br.fixtureManager.SetupAll(ctx); err != nil {
		return []*core.TestResult[Output]{{
			TestCase:  "fixture_setup",
			Error:     fmt.Sprintf("fixture setup error: %v", err),
			Timestamp: time.Now(),
		}}
	}
	defer br.fixtureManager.TeardownAll(ctx)

	// 执行 BeforeAll 钩子
	if err := br.lifecycleHooks.ExecuteBeforeAll(ctx, suite); err != nil {
		return []*core.TestResult[Output]{{
			TestCase:  "before_all_hook",
			Error:     fmt.Sprintf("BeforeAll hook error: %v", err),
			Timestamp: time.Now(),
		}}
	}

	results := make([]*core.TestResult[Output], len(suite.TestCases))

	if br.options.Concurrency <= 1 {
		// 串行执行
		for i, tc := range suite.TestCases {
			results[i] = br.RunTestCase(ctx, tc)
			if br.options.FailFast && results[i].Error != "" {
				break
			}
		}
	} else {
		// 并发执行
		var wg sync.WaitGroup
		semaphore := make(chan struct{}, br.options.Concurrency)

		for i, tc := range suite.TestCases {
			wg.Add(1)
			go func(index int, testCase *core.TestCase[Input, Output]) {
				defer wg.Done()
				semaphore <- struct{}{}
				defer func() { <-semaphore }()

				results[index] = br.RunTestCase(ctx, testCase)
			}(i, tc)
		}

		wg.Wait()
	}

	// 执行 AfterAll 钩子
	_ = br.lifecycleHooks.ExecuteAfterAll(ctx, suite, results)

	return results
}

