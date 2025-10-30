package dataset

import (
	"context"
	"fmt"

	"github.com/yongPhone/agentbench/core"
)

// ============================================================================
// 数据生成器
// ============================================================================

// DataGenerator 数据生成器接口
type DataGenerator[Input any] interface {
	Generate(ctx context.Context, count int) ([]Input, error)
}

// GeneratorFunc 函数类型的数据生成器
type GeneratorFunc[Input any] func(ctx context.Context, count int) ([]Input, error)

// Generate 实现 DataGenerator 接口
func (f GeneratorFunc[Input]) Generate(ctx context.Context, count int) ([]Input, error) {
	return f(ctx, count)
}

// ============================================================================
// 生成器加载器
// ============================================================================

// GeneratorLoader 使用生成器创建数据集
type GeneratorLoader[Input, Output any] struct {
	generator     DataGenerator[Input]
	count         int
	nameTemplate  string
	defaultScorer core.Scorer[Input, Output]
}

// GeneratorLoaderConfig 生成器加载器配置
type GeneratorLoaderConfig[Input, Output any] struct {
	Generator     DataGenerator[Input]
	Count         int
	NameTemplate  string
	DefaultScorer core.Scorer[Input, Output]
}

// NewGeneratorLoader 创建生成器加载器
func NewGeneratorLoader[Input, Output any](config GeneratorLoaderConfig[Input, Output]) *GeneratorLoader[Input, Output] {
	if config.NameTemplate == "" {
		config.NameTemplate = "generated_test_%d"
	}
	return &GeneratorLoader[Input, Output]{
		generator:     config.Generator,
		count:         config.Count,
		nameTemplate:  config.NameTemplate,
		defaultScorer: config.DefaultScorer,
	}
}

// Load 生成并加载数据集
func (l *GeneratorLoader[Input, Output]) Load(ctx context.Context) (*core.TestSuite[Input, Output], error) {
	inputs, err := l.generator.Generate(ctx, l.count)
	if err != nil {
		return nil, fmt.Errorf("failed to generate data: %w", err)
	}

	suite := core.NewTestSuite[Input, Output]("generated_suite")

	for i, input := range inputs {
		tc := &core.TestCase[Input, Output]{
			Name:   fmt.Sprintf(l.nameTemplate, i),
			Input:  input,
			Scorer: l.defaultScorer,
		}
		suite.AddTestCase(tc)
	}

	return suite, nil
}

// ============================================================================
// 预定义生成器
// ============================================================================

// RangeGenerator 范围生成器（生成数字序列）
type RangeGenerator struct {
	Start int
	Step  int
}

// Generate 生成数字序列
func (g *RangeGenerator) Generate(ctx context.Context, count int) ([]int, error) {
	result := make([]int, count)
	for i := 0; i < count; i++ {
		result[i] = g.Start + i*g.Step
	}
	return result, nil
}

// TemplateGenerator 模板生成器
type TemplateGenerator struct {
	Template string
}

// Generate 根据模板生成字符串
func (g *TemplateGenerator) Generate(ctx context.Context, count int) ([]string, error) {
	result := make([]string, count)
	for i := 0; i < count; i++ {
		result[i] = fmt.Sprintf(g.Template, i)
	}
	return result, nil
}

