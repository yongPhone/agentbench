package core

import (
	"encoding/json"
	"time"
)

// ============================================================================
// 测试用例类型定义
// ============================================================================

// TestCase 定义单个测试用例
type TestCase[Input, Output any] struct {
	Name    string                `json:"name"`
	Input   Input                 `json:"input"`
	Scorer  Scorer[Input, Output] `json:"-"`
	Timeout time.Duration         `json:"timeout,omitempty"`
}

// TestResult 测试结果
type TestResult[Output any] struct {
	TestCase  string        `json:"test_case"`
	Output    Output        `json:"output"`
	Score     *Score        `json:"score"`
	Error     string        `json:"error,omitempty"`
	Duration  time.Duration `json:"duration"`
	Timestamp time.Time     `json:"timestamp"`
}

// TestSuite 测试套件
type TestSuite[Input, Output any] struct {
	Name      string                     `json:"name"`
	TestCases []*TestCase[Input, Output] `json:"test_cases"`
}

// TestConfig 测试配置（用于从 JSON 加载）
type TestConfig struct {
	Name      string           `json:"name"`
	TestCases []TestCaseConfig `json:"test_cases"`
}

// TestCaseConfig 测试用例配置
type TestCaseConfig struct {
	Name         string          `json:"name"`
	Input        json.RawMessage `json:"input"`
	ScorerConfig *ScorerConfig   `json:"scorer"`
	Timeout      time.Duration   `json:"timeout,omitempty"`
}

// ============================================================================
// 测试用例实现
// ============================================================================

// NewTestSuite 创建新的测试套件
func NewTestSuite[Input, Output any](name string) *TestSuite[Input, Output] {
	return &TestSuite[Input, Output]{
		Name:      name,
		TestCases: make([]*TestCase[Input, Output], 0),
	}
}

// AddTestCase 添加测试用例
func (ts *TestSuite[Input, Output]) AddTestCase(tc *TestCase[Input, Output]) {
	ts.TestCases = append(ts.TestCases, tc)
}

// LoadTestSuiteFromJSON 从 JSON 加载测试套件
func LoadTestSuiteFromJSON[Input, Output any](
	data []byte,
	registry *ScorerRegistry[Input, Output],
) (*TestSuite[Input, Output], error) {
	var config TestConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	suite := NewTestSuite[Input, Output](config.Name)

	for _, tcConfig := range config.TestCases {
		var input Input
		if err := json.Unmarshal(tcConfig.Input, &input); err != nil {
			return nil, err
		}

		var scorer Scorer[Input, Output]
		var err error
		if tcConfig.ScorerConfig != nil {
			scorer, err = registry.Create(tcConfig.ScorerConfig)
			if err != nil {
				return nil, err
			}
		}

		tc := &TestCase[Input, Output]{
			Name:    tcConfig.Name,
			Input:   input,
			Scorer:  scorer,
			Timeout: tcConfig.Timeout,
		}

		suite.AddTestCase(tc)
	}

	return suite, nil
}

