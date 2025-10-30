package plugins

import (
	"context"

	"github.com/yongPhone/agentbench/core"
	"github.com/yongPhone/agentbench/reporters"
)

// ============================================================================
// 插件接口
// ============================================================================

// Plugin 定义插件接口
type Plugin[Input, Output any] interface {
	// Name 返回插件名称
	Name() string

	// Initialize 初始化插件
	Initialize() error

	// OnBeforeRun 在测试运行前执行
	OnBeforeRun(ctx context.Context, suite *core.TestSuite[Input, Output]) error

	// OnAfterRun 在测试运行后执行
	OnAfterRun(ctx context.Context, suite *core.TestSuite[Input, Output], results []*core.TestResult[Output]) error

	// OnTestStart 测试开始时执行
	OnTestStart(ctx context.Context, tc *core.TestCase[Input, Output]) error

	// OnTestEnd 测试结束时执行
	OnTestEnd(ctx context.Context, result *core.TestResult[Output]) error

	// Shutdown 关闭插件
	Shutdown() error
}

// ============================================================================
// 插件管理器
// ============================================================================

// PluginManager 插件管理器
type PluginManager[Input, Output any] struct {
	plugins []Plugin[Input, Output]
}

// NewPluginManager 创建插件管理器
func NewPluginManager[Input, Output any]() *PluginManager[Input, Output] {
	return &PluginManager[Input, Output]{
		plugins: make([]Plugin[Input, Output], 0),
	}
}

// Register 注册插件
func (pm *PluginManager[Input, Output]) Register(plugin Plugin[Input, Output]) error {
	if err := plugin.Initialize(); err != nil {
		return err
	}
	pm.plugins = append(pm.plugins, plugin)
	return nil
}

// OnBeforeRun 执行所有插件的 OnBeforeRun
func (pm *PluginManager[Input, Output]) OnBeforeRun(ctx context.Context, suite *core.TestSuite[Input, Output]) error {
	for _, plugin := range pm.plugins {
		if err := plugin.OnBeforeRun(ctx, suite); err != nil {
			return err
		}
	}
	return nil
}

// OnAfterRun 执行所有插件的 OnAfterRun
func (pm *PluginManager[Input, Output]) OnAfterRun(ctx context.Context, suite *core.TestSuite[Input, Output], results []*core.TestResult[Output]) error {
	for _, plugin := range pm.plugins {
		if err := plugin.OnAfterRun(ctx, suite, results); err != nil {
			return err
		}
	}
	return nil
}

// OnTestStart 执行所有插件的 OnTestStart
func (pm *PluginManager[Input, Output]) OnTestStart(ctx context.Context, tc *core.TestCase[Input, Output]) error {
	for _, plugin := range pm.plugins {
		if err := plugin.OnTestStart(ctx, tc); err != nil {
			return err
		}
	}
	return nil
}

// OnTestEnd 执行所有插件的 OnTestEnd
func (pm *PluginManager[Input, Output]) OnTestEnd(ctx context.Context, result *core.TestResult[Output]) error {
	for _, plugin := range pm.plugins {
		if err := plugin.OnTestEnd(ctx, result); err != nil {
			return err
		}
	}
	return nil
}

// Shutdown 关闭所有插件
func (pm *PluginManager[Input, Output]) Shutdown() error {
	var lastErr error
	for i := len(pm.plugins) - 1; i >= 0; i-- {
		if err := pm.plugins[i].Shutdown(); err != nil {
			lastErr = err
		}
	}
	return lastErr
}

// ============================================================================
// 基础插件实现
// ============================================================================

// BasePlugin 提供插件的默认实现
type BasePlugin[Input, Output any] struct {
	PluginName string
}

func (p *BasePlugin[Input, Output]) Name() string {
	return p.PluginName
}

func (p *BasePlugin[Input, Output]) Initialize() error {
	return nil
}

func (p *BasePlugin[Input, Output]) OnBeforeRun(ctx context.Context, suite *core.TestSuite[Input, Output]) error {
	return nil
}

func (p *BasePlugin[Input, Output]) OnAfterRun(ctx context.Context, suite *core.TestSuite[Input, Output], results []*core.TestResult[Output]) error {
	return nil
}

func (p *BasePlugin[Input, Output]) OnTestStart(ctx context.Context, tc *core.TestCase[Input, Output]) error {
	return nil
}

func (p *BasePlugin[Input, Output]) OnTestEnd(ctx context.Context, result *core.TestResult[Output]) error {
	return nil
}

func (p *BasePlugin[Input, Output]) Shutdown() error {
	return nil
}

// ============================================================================
// 内置插件：报告生成插件
// ============================================================================

// ReporterPlugin 报告生成插件
type ReporterPlugin[Output any] struct {
	BasePlugin[any, Output]
	reporter  reporters.Reporter[Output]
	suiteName string
	outputPath string
}

// NewReporterPlugin 创建报告生成插件
func NewReporterPlugin[Output any](reporter reporters.Reporter[Output], outputPath string) *ReporterPlugin[Output] {
	return &ReporterPlugin[Output]{
		BasePlugin: BasePlugin[any, Output]{PluginName: "ReporterPlugin"},
		reporter:   reporter,
		outputPath: outputPath,
	}
}

func (p *ReporterPlugin[Output]) OnBeforeRun(ctx context.Context, suite *core.TestSuite[any, Output]) error {
	p.suiteName = suite.Name
	return nil
}

func (p *ReporterPlugin[Output]) OnAfterRun(ctx context.Context, suite *core.TestSuite[any, Output], results []*core.TestResult[Output]) error {
	report := reporters.CreateBenchmarkReport(p.suiteName, results)
	content, err := p.reporter.Generate(report)
	if err != nil {
		return err
	}

	// 这里可以将内容写入文件
	_ = content
	_ = p.outputPath

	return nil
}

// ============================================================================
// 内置插件：日志插件
// ============================================================================

// LoggerPlugin 日志插件
type LoggerPlugin[Input, Output any] struct {
	BasePlugin[Input, Output]
	Logger func(level string, format string, args ...interface{})
}

// NewLoggerPlugin 创建日志插件
func NewLoggerPlugin[Input, Output any](logger func(level string, format string, args ...interface{})) *LoggerPlugin[Input, Output] {
	return &LoggerPlugin[Input, Output]{
		BasePlugin: BasePlugin[Input, Output]{PluginName: "LoggerPlugin"},
		Logger:     logger,
	}
}

func (p *LoggerPlugin[Input, Output]) OnBeforeRun(ctx context.Context, suite *core.TestSuite[Input, Output]) error {
	p.Logger("INFO", "Starting test suite: %s with %d test cases", suite.Name, len(suite.TestCases))
	return nil
}

func (p *LoggerPlugin[Input, Output]) OnAfterRun(ctx context.Context, suite *core.TestSuite[Input, Output], results []*core.TestResult[Output]) error {
	passed := 0
	for _, result := range results {
		if result.Error == "" {
			passed++
		}
	}
	p.Logger("INFO", "Test suite completed: %d/%d passed", passed, len(results))
	return nil
}

func (p *LoggerPlugin[Input, Output]) OnTestStart(ctx context.Context, tc *core.TestCase[Input, Output]) error {
	p.Logger("DEBUG", "Starting test: %s", tc.Name)
	return nil
}

func (p *LoggerPlugin[Input, Output]) OnTestEnd(ctx context.Context, result *core.TestResult[Output]) error {
	if result.Error != "" {
		p.Logger("ERROR", "Test failed: %s - %s", result.TestCase, result.Error)
	} else {
		p.Logger("INFO", "Test passed: %s (%.2f)", result.TestCase, result.Score.Value)
	}
	return nil
}

