package builtin

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/yongPhone/agentbench/core"
)

// ============================================================================
// 内置 Scorer 类型定义
// ============================================================================

// ExactMatchScorer 精确匹配评分器
type ExactMatchScorer struct {
	expected string
}

// ContainsScorer 包含评分器
type ContainsScorer struct {
	keywords      []string
	caseSensitive bool
}

// LengthScorer 长度评分器
type LengthScorer struct {
	minLength int
	maxLength int
}

// JSONValidScorer JSON 有效性评分器
type JSONValidScorer struct{}

// RegexScorer 正则表达式评分器
type RegexScorer struct {
	pattern string
}

// ============================================================================
// 内置 Scorer 实现
// ============================================================================

// NewExactMatchScorer 创建精确匹配评分器
func NewExactMatchScorer(expected string) *ExactMatchScorer {
	return &ExactMatchScorer{expected: expected}
}

// Score 实现 Scorer 接口
func (s *ExactMatchScorer) Score(ctx context.Context, input any, output any) (*core.Score, error) {
	actual := fmt.Sprintf("%v", output)
	if actual == s.expected {
		return &core.Score{
			Value:  1.0,
			Reason: "exact match",
		}, nil
	}
	return &core.Score{
		Value:  0.0,
		Reason: "no match",
		Details: map[string]interface{}{
			"expected": s.expected,
			"actual":   actual,
		},
	}, nil
}

// NewContainsScorer 创建包含评分器
func NewContainsScorer(keywords []string, caseSensitive bool) *ContainsScorer {
	return &ContainsScorer{
		keywords:      keywords,
		caseSensitive: caseSensitive,
	}
}

// Score 实现 Scorer 接口
func (s *ContainsScorer) Score(ctx context.Context, input any, output any) (*core.Score, error) {
	content := fmt.Sprintf("%v", output)
	if !s.caseSensitive {
		content = strings.ToLower(content)
	}

	matches := 0
	matchedKeywords := []string{}

	for _, keyword := range s.keywords {
		searchKeyword := keyword
		if !s.caseSensitive {
			searchKeyword = strings.ToLower(keyword)
		}

		if strings.Contains(content, searchKeyword) {
			matches++
			matchedKeywords = append(matchedKeywords, keyword)
		}
	}

	score := float64(matches) / float64(len(s.keywords))
	return &core.Score{
		Value: score,
		Details: map[string]interface{}{
			"matches":          matches,
			"total":            len(s.keywords),
			"matched_keywords": matchedKeywords,
		},
		Reason: fmt.Sprintf("matched %d/%d keywords", matches, len(s.keywords)),
	}, nil
}

// NewLengthScorer 创建长度评分器
func NewLengthScorer(minLength, maxLength int) *LengthScorer {
	return &LengthScorer{
		minLength: minLength,
		maxLength: maxLength,
	}
}

// Score 实现 Scorer 接口
func (s *LengthScorer) Score(ctx context.Context, input any, output any) (*core.Score, error) {
	content := fmt.Sprintf("%v", output)
	length := len(content)

	if length < s.minLength {
		return &core.Score{
			Value:  0.0,
			Reason: fmt.Sprintf("too short: %d < %d", length, s.minLength),
			Details: map[string]interface{}{
				"length":     length,
				"min_length": s.minLength,
			},
		}, nil
	}

	if length > s.maxLength {
		return &core.Score{
			Value:  0.0,
			Reason: fmt.Sprintf("too long: %d > %d", length, s.maxLength),
			Details: map[string]interface{}{
				"length":     length,
				"max_length": s.maxLength,
			},
		}, nil
	}

	return &core.Score{
		Value:  1.0,
		Reason: "length in range",
		Details: map[string]interface{}{
			"length":     length,
			"min_length": s.minLength,
			"max_length": s.maxLength,
		},
	}, nil
}

// NewJSONValidScorer 创建 JSON 有效性评分器
func NewJSONValidScorer() *JSONValidScorer {
	return &JSONValidScorer{}
}

// Score 实现 Scorer 接口
func (s *JSONValidScorer) Score(ctx context.Context, input any, output any) (*core.Score, error) {
	content := fmt.Sprintf("%v", output)
	var js any
	err := json.Unmarshal([]byte(content), &js)

	if err != nil {
		return &core.Score{
			Value:  0.0,
			Reason: fmt.Sprintf("invalid JSON: %v", err),
		}, nil
	}

	return &core.Score{
		Value:  1.0,
		Reason: "valid JSON",
	}, nil
}

// ============================================================================
// 泛型包装函数
// ============================================================================

// WrapExactMatchScorer 包装为泛型 Scorer
func WrapExactMatchScorer[Input, Output any](scorer *ExactMatchScorer) core.Scorer[Input, Output] {
	return core.ScorerFunc[Input, Output](func(ctx context.Context, input Input, output Output) (*core.Score, error) {
		return scorer.Score(ctx, input, output)
	})
}

// WrapContainsScorer 包装为泛型 Scorer
func WrapContainsScorer[Input, Output any](scorer *ContainsScorer) core.Scorer[Input, Output] {
	return core.ScorerFunc[Input, Output](func(ctx context.Context, input Input, output Output) (*core.Score, error) {
		return scorer.Score(ctx, input, output)
	})
}

// WrapLengthScorer 包装为泛型 Scorer
func WrapLengthScorer[Input, Output any](scorer *LengthScorer) core.Scorer[Input, Output] {
	return core.ScorerFunc[Input, Output](func(ctx context.Context, input Input, output Output) (*core.Score, error) {
		return scorer.Score(ctx, input, output)
	})
}

// WrapJSONValidScorer 包装为泛型 Scorer
func WrapJSONValidScorer[Input, Output any](scorer *JSONValidScorer) core.Scorer[Input, Output] {
	return core.ScorerFunc[Input, Output](func(ctx context.Context, input Input, output Output) (*core.Score, error) {
		return scorer.Score(ctx, input, output)
	})
}

// ============================================================================
// 注册内置评分器
// ============================================================================

// RegisterAll 注册所有内置评分器
func RegisterAll[Input, Output any](registry *core.ScorerRegistry[Input, Output]) {
	// exact_match
	registry.Register("exact_match", func(config *core.ScorerConfig) (core.Scorer[Input, Output], error) {
		expected, ok := config.Config["expected"].(string)
		if !ok {
			return nil, fmt.Errorf("exact_match requires 'expected' (string)")
		}
		baseScorer := NewExactMatchScorer(expected)
		return core.ScorerFunc[Input, Output](func(ctx context.Context, input Input, output Output) (*core.Score, error) {
			return baseScorer.Score(ctx, input, output)
		}), nil
	})

	// contains
	registry.Register("contains", func(config *core.ScorerConfig) (core.Scorer[Input, Output], error) {
		keywordsRaw, ok := config.Config["keywords"].([]interface{})
		if !ok {
			return nil, fmt.Errorf("contains requires 'keywords' (array)")
		}
		keywords := make([]string, len(keywordsRaw))
		for i, v := range keywordsRaw {
			keywords[i] = fmt.Sprintf("%v", v)
		}

		caseSensitive := false
		if cs, ok := config.Config["case_sensitive"].(bool); ok {
			caseSensitive = cs
		}

		baseScorer := NewContainsScorer(keywords, caseSensitive)
		return core.ScorerFunc[Input, Output](func(ctx context.Context, input Input, output Output) (*core.Score, error) {
			return baseScorer.Score(ctx, input, output)
		}), nil
	})

	// length
	registry.Register("length", func(config *core.ScorerConfig) (core.Scorer[Input, Output], error) {
		minLength, ok1 := config.Config["min_length"].(float64)
		maxLength, ok2 := config.Config["max_length"].(float64)
		if !ok1 || !ok2 {
			return nil, fmt.Errorf("length requires 'min_length' and 'max_length' (numbers)")
		}
		baseScorer := NewLengthScorer(int(minLength), int(maxLength))
		return core.ScorerFunc[Input, Output](func(ctx context.Context, input Input, output Output) (*core.Score, error) {
			return baseScorer.Score(ctx, input, output)
		}), nil
	})

	// json_valid
	registry.Register("json_valid", func(config *core.ScorerConfig) (core.Scorer[Input, Output], error) {
		baseScorer := NewJSONValidScorer()
		return core.ScorerFunc[Input, Output](func(ctx context.Context, input Input, output Output) (*core.Score, error) {
			return baseScorer.Score(ctx, input, output)
		}), nil
	})
}

