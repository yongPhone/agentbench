package llm

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/yongPhone/agentbench/core"
)

// ============================================================================
// LLM 评分器
// ============================================================================

// LLMClient 定义 LLM 客户端接口
type LLMClient interface {
	// GenerateResponse 生成响应
	GenerateResponse(ctx context.Context, prompt string) (string, error)
}

// LLMScorer LLM 评分器（LLM-as-Judge）
type LLMScorer[Input, Output any] struct {
	client         LLMClient
	promptTemplate string
	parseResponse  func(response string) (*core.Score, error)
}

// LLMScorerConfig LLM 评分器配置
type LLMScorerConfig struct {
	PromptTemplate string  `json:"prompt_template"`
	Model          string  `json:"model"`
	Temperature    float64 `json:"temperature"`
}

// NewLLMScorer 创建 LLM 评分器
func NewLLMScorer[Input, Output any](
	client LLMClient,
	promptTemplate string,
	parseResponse func(response string) (*core.Score, error),
) *LLMScorer[Input, Output] {
	if parseResponse == nil {
		parseResponse = DefaultResponseParser
	}
	return &LLMScorer[Input, Output]{
		client:         client,
		promptTemplate: promptTemplate,
		parseResponse:  parseResponse,
	}
}

// Score 实现 Scorer 接口
func (s *LLMScorer[Input, Output]) Score(ctx context.Context, input Input, output Output) (*core.Score, error) {
	prompt := fmt.Sprintf(s.promptTemplate, input, output)
	response, err := s.client.GenerateResponse(ctx, prompt)
	if err != nil {
		return nil, fmt.Errorf("LLM scoring failed: %w", err)
	}

	return s.parseResponse(response)
}

// DefaultResponseParser 默认的响应解析器
func DefaultResponseParser(response string) (*core.Score, error) {
	var result struct {
		Score  float64 `json:"score"`
		Reason string  `json:"reason"`
	}

	if err := json.Unmarshal([]byte(response), &result); err != nil {
		return nil, fmt.Errorf("failed to parse LLM response: %w", err)
	}

	return &core.Score{
		Value:  result.Score,
		Reason: result.Reason,
	}, nil
}

// ============================================================================
// 预定义的 LLM 评分模板
// ============================================================================

const (
	// AccuracyPromptTemplate 准确性评分模板
	AccuracyPromptTemplate = `
Please evaluate the accuracy of the following AI agent response.

Input: %v
Output: %v

Rate the accuracy on a scale of 0.0 to 1.0, where:
- 1.0 = Completely accurate
- 0.5 = Partially accurate
- 0.0 = Completely inaccurate

Respond in JSON format:
{
  "score": <float between 0.0 and 1.0>,
  "reason": "<brief explanation>"
}
`

	// CompletenessPromptTemplate 完整性评分模板
	CompletenessPromptTemplate = `
Please evaluate the completeness of the following AI agent response.

Input: %v
Output: %v

Rate the completeness on a scale of 0.0 to 1.0, where:
- 1.0 = Fully complete and comprehensive
- 0.5 = Partially complete
- 0.0 = Incomplete or missing critical information

Respond in JSON format:
{
  "score": <float between 0.0 and 1.0>,
  "reason": "<brief explanation>"
}
`

	// HelpfulnessPromptTemplate 有用性评分模板
	HelpfulnessPromptTemplate = `
Please evaluate the helpfulness of the following AI agent response.

Input: %v
Output: %v

Rate the helpfulness on a scale of 0.0 to 1.0, where:
- 1.0 = Very helpful and actionable
- 0.5 = Somewhat helpful
- 0.0 = Not helpful at all

Respond in JSON format:
{
  "score": <float between 0.0 and 1.0>,
  "reason": "<brief explanation>"
}
`
)

// ============================================================================
// 多维度 LLM 评分器
// ============================================================================

// MultiDimensionalLLMScorer 多维度评分器
type MultiDimensionalLLMScorer[Input, Output any] struct {
	scorers map[string]*LLMScorer[Input, Output]
	weights map[string]float64
}

// NewMultiDimensionalLLMScorer 创建多维度评分器
func NewMultiDimensionalLLMScorer[Input, Output any](
	scorers map[string]*LLMScorer[Input, Output],
	weights map[string]float64,
) *MultiDimensionalLLMScorer[Input, Output] {
	if weights == nil {
		weights = make(map[string]float64)
		weight := 1.0 / float64(len(scorers))
		for dimension := range scorers {
			weights[dimension] = weight
		}
	}
	return &MultiDimensionalLLMScorer[Input, Output]{
		scorers: scorers,
		weights: weights,
	}
}

// Score 实现 Scorer 接口
func (s *MultiDimensionalLLMScorer[Input, Output]) Score(ctx context.Context, input Input, output Output) (*core.Score, error) {
	totalScore := 0.0
	details := make(map[string]interface{})
	reasons := []string{}

	for dimension, scorer := range s.scorers {
		score, err := scorer.Score(ctx, input, output)
		if err != nil {
			return nil, fmt.Errorf("dimension %s scoring failed: %w", dimension, err)
		}

		weight := s.weights[dimension]
		totalScore += score.Value * weight

		details[dimension] = map[string]interface{}{
			"score":  score.Value,
			"reason": score.Reason,
			"weight": weight,
		}
		reasons = append(reasons, fmt.Sprintf("%s: %s", dimension, score.Reason))
	}

	return &core.Score{
		Value:   totalScore,
		Details: details,
		Reason:  fmt.Sprintf("Multi-dimensional score: %v", reasons),
	}, nil
}
