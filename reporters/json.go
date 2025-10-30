package reporters

import (
	"encoding/json"
)

// ============================================================================
// JSON 报告生成器
// ============================================================================

// JSONReporter JSON 格式报告生成器
type JSONReporter[Output any] struct {
	Pretty bool // 是否格式化输出
}

// NewJSONReporter 创建 JSON 报告生成器
func NewJSONReporter[Output any](pretty bool) *JSONReporter[Output] {
	return &JSONReporter[Output]{Pretty: pretty}
}

// Generate 生成 JSON 报告
func (r *JSONReporter[Output]) Generate(report *BenchmarkReport[Output]) (string, error) {
	var data []byte
	var err error

	if r.Pretty {
		data, err = json.MarshalIndent(report, "", "  ")
	} else {
		data, err = json.Marshal(report)
	}

	if err != nil {
		return "", err
	}

	return string(data), nil
}

