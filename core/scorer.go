package core

import (
	"context"
	"encoding/json"
)

// ============================================================================
// Scorer 接口和类型定义
// ============================================================================

// Scorer 定义评分器接口
type Scorer[Input, Output any] interface {
	// Score 对输入和输出进行评分
	Score(ctx context.Context, input Input, output Output) (*Score, error)
}

// Score 表示评分结果
type Score struct {
	Value   float64                `json:"value"`
	Details map[string]interface{} `json:"details,omitempty"`
	Reason  string                 `json:"reason,omitempty"`
}

// ScorerFunc 函数类型的评分器
type ScorerFunc[Input, Output any] func(ctx context.Context, input Input, output Output) (*Score, error)

// ScorerConfig 评分器配置
type ScorerConfig struct {
	Type   string                 `json:"type"`
	Config map[string]interface{} `json:"config"`
}

// ScorerFactory 评分器工厂函数
type ScorerFactory[Input, Output any] func(config *ScorerConfig) (Scorer[Input, Output], error)

// ScorerRegistry 评分器注册表
type ScorerRegistry[Input, Output any] struct {
	factories map[string]ScorerFactory[Input, Output]
}

// CompositeScorer 组合多个评分器
type CompositeScorer[Input, Output any] struct {
	scorers []Scorer[Input, Output]
	weights []float64
}

// ============================================================================
// Scorer 实现
// ============================================================================

// Score 实现 Scorer 接口（ScorerFunc）
func (f ScorerFunc[Input, Output]) Score(ctx context.Context, input Input, output Output) (*Score, error) {
	return f(ctx, input, output)
}

// NewScorerRegistry 创建新的评分器注册表
func NewScorerRegistry[Input, Output any]() *ScorerRegistry[Input, Output] {
	return &ScorerRegistry[Input, Output]{
		factories: make(map[string]ScorerFactory[Input, Output]),
	}
}

// Register 注册评分器工厂
func (r *ScorerRegistry[Input, Output]) Register(name string, factory ScorerFactory[Input, Output]) {
	r.factories[name] = factory
}

// Create 从配置创建评分器
func (r *ScorerRegistry[Input, Output]) Create(config *ScorerConfig) (Scorer[Input, Output], error) {
	factory, ok := r.factories[config.Type]
	if !ok {
		return nil, &ErrUnknownScorerType{Type: config.Type}
	}
	return factory(config)
}

// CreateFromJSON 从 JSON 配置创建评分器
func (r *ScorerRegistry[Input, Output]) CreateFromJSON(data []byte) (Scorer[Input, Output], error) {
	var config ScorerConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, err
	}
	return r.Create(&config)
}

// NewCompositeScorer 创建组合评分器
func NewCompositeScorer[Input, Output any](scorers []Scorer[Input, Output], weights []float64) *CompositeScorer[Input, Output] {
	if len(weights) == 0 {
		weights = make([]float64, len(scorers))
		weight := 1.0 / float64(len(scorers))
		for i := range weights {
			weights[i] = weight
		}
	}
	return &CompositeScorer[Input, Output]{
		scorers: scorers,
		weights: weights,
	}
}

// Score 实现 Scorer 接口（CompositeScorer）
func (c *CompositeScorer[Input, Output]) Score(ctx context.Context, input Input, output Output) (*Score, error) {
	totalScore := 0.0
	details := make(map[string]interface{})

	for i, scorer := range c.scorers {
		score, err := scorer.Score(ctx, input, output)
		if err != nil {
			return nil, err
		}
		totalScore += score.Value * c.weights[i]
		details[string(rune('A'+i))] = score
	}

	return &Score{
		Value:   totalScore,
		Details: details,
		Reason:  "composite score",
	}, nil
}

