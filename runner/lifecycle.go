package runner

import (
	"context"

	"github.com/yongPhone/agentbench/core"
)

// ============================================================================
// 生命周期钩子
// ============================================================================

// LifecycleHooks 定义测试生命周期钩子
type LifecycleHooks[Input, Output any] struct {
	// BeforeAll 在所有测试前执行
	BeforeAll func(ctx context.Context, suite *core.TestSuite[Input, Output]) error

	// AfterAll 在所有测试后执行
	AfterAll func(ctx context.Context, suite *core.TestSuite[Input, Output], results []*core.TestResult[Output]) error

	// BeforeEach 在每个测试前执行
	BeforeEach func(ctx context.Context, tc *core.TestCase[Input, Output]) error

	// AfterEach 在每个测试后执行
	AfterEach func(ctx context.Context, tc *core.TestCase[Input, Output], result *core.TestResult[Output]) error

	// OnTestSuccess 测试成功时执行
	OnTestSuccess func(ctx context.Context, tc *core.TestCase[Input, Output], result *core.TestResult[Output]) error

	// OnTestFailure 测试失败时执行
	OnTestFailure func(ctx context.Context, tc *core.TestCase[Input, Output], result *core.TestResult[Output]) error
}

// NewLifecycleHooks 创建新的生命周期钩子
func NewLifecycleHooks[Input, Output any]() *LifecycleHooks[Input, Output] {
	return &LifecycleHooks[Input, Output]{}
}

// ExecuteBeforeAll 执行 BeforeAll 钩子
func (lh *LifecycleHooks[Input, Output]) ExecuteBeforeAll(ctx context.Context, suite *core.TestSuite[Input, Output]) error {
	if lh.BeforeAll != nil {
		return lh.BeforeAll(ctx, suite)
	}
	return nil
}

// ExecuteAfterAll 执行 AfterAll 钩子
func (lh *LifecycleHooks[Input, Output]) ExecuteAfterAll(ctx context.Context, suite *core.TestSuite[Input, Output], results []*core.TestResult[Output]) error {
	if lh.AfterAll != nil {
		return lh.AfterAll(ctx, suite, results)
	}
	return nil
}

// ExecuteBeforeEach 执行 BeforeEach 钩子
func (lh *LifecycleHooks[Input, Output]) ExecuteBeforeEach(ctx context.Context, tc *core.TestCase[Input, Output]) error {
	if lh.BeforeEach != nil {
		return lh.BeforeEach(ctx, tc)
	}
	return nil
}

// ExecuteAfterEach 执行 AfterEach 钩子
func (lh *LifecycleHooks[Input, Output]) ExecuteAfterEach(ctx context.Context, tc *core.TestCase[Input, Output], result *core.TestResult[Output]) error {
	if lh.AfterEach != nil {
		return lh.AfterEach(ctx, tc, result)
	}
	return nil
}

// ExecuteOnTestSuccess 执行 OnTestSuccess 钩子
func (lh *LifecycleHooks[Input, Output]) ExecuteOnTestSuccess(ctx context.Context, tc *core.TestCase[Input, Output], result *core.TestResult[Output]) error {
	if lh.OnTestSuccess != nil {
		return lh.OnTestSuccess(ctx, tc, result)
	}
	return nil
}

// ExecuteOnTestFailure 执行 OnTestFailure 钩子
func (lh *LifecycleHooks[Input, Output]) ExecuteOnTestFailure(ctx context.Context, tc *core.TestCase[Input, Output], result *core.TestResult[Output]) error {
	if lh.OnTestFailure != nil {
		return lh.OnTestFailure(ctx, tc, result)
	}
	return nil
}

// ============================================================================
// 夹具 (Fixtures)
// ============================================================================

// Fixture 定义测试夹具接口
type Fixture interface {
	Setup(ctx context.Context) error
	Teardown(ctx context.Context) error
}

// FixtureManager 夹具管理器
type FixtureManager struct {
	fixtures []Fixture
}

// NewFixtureManager 创建新的夹具管理器
func NewFixtureManager() *FixtureManager {
	return &FixtureManager{
		fixtures: make([]Fixture, 0),
	}
}

// Register 注册夹具
func (fm *FixtureManager) Register(fixture Fixture) {
	fm.fixtures = append(fm.fixtures, fixture)
}

// SetupAll 设置所有夹具
func (fm *FixtureManager) SetupAll(ctx context.Context) error {
	for _, fixture := range fm.fixtures {
		if err := fixture.Setup(ctx); err != nil {
			return err
		}
	}
	return nil
}

// TeardownAll 清理所有夹具
func (fm *FixtureManager) TeardownAll(ctx context.Context) error {
	var lastErr error
	for i := len(fm.fixtures) - 1; i >= 0; i-- {
		if err := fm.fixtures[i].Teardown(ctx); err != nil {
			lastErr = err
		}
	}
	return lastErr
}

