package reporters

import (
	"fmt"
	"strings"
)

// ============================================================================
// 文本报告生成器
// ============================================================================

// TextReporter 文本格式报告生成器
type TextReporter[Output any] struct{}

// NewTextReporter 创建文本报告生成器
func NewTextReporter[Output any]() *TextReporter[Output] {
	return &TextReporter[Output]{}
}

// Generate 生成文本报告
func (r *TextReporter[Output]) Generate(report *BenchmarkReport[Output]) (string, error) {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("Test Suite: %s\n", report.SuiteName))
	sb.WriteString(fmt.Sprintf("==================%s\n", strings.Repeat("=", len(report.SuiteName))))
	sb.WriteString(fmt.Sprintf("Total Tests:   %d\n", report.TotalTests))
	sb.WriteString(fmt.Sprintf("Passed:        %d\n", report.PassedTests))
	sb.WriteString(fmt.Sprintf("Failed:        %d\n", report.FailedTests))
	sb.WriteString(fmt.Sprintf("Average Score: %.2f\n", report.AverageScore))
	sb.WriteString(fmt.Sprintf("Total Time:    %v\n", report.TotalTime))

	if report.Statistics != nil {
		sb.WriteString("\nStatistics:\n")
		sb.WriteString(fmt.Sprintf("  Success Rate:  %.2f%%\n", report.Statistics.SuccessRate*100))
		sb.WriteString(fmt.Sprintf("  Duration (min/avg/max): %v / %v / %v\n",
			report.Statistics.MinDuration,
			report.Statistics.AvgDuration,
			report.Statistics.MaxDuration))
		sb.WriteString(fmt.Sprintf("  Duration (P50/P90/P99): %v / %v / %v\n",
			report.Statistics.P50Duration,
			report.Statistics.P90Duration,
			report.Statistics.P99Duration))
		if report.Statistics.AvgScore > 0 {
			sb.WriteString(fmt.Sprintf("  Score (min/avg/max):    %.2f / %.2f / %.2f\n",
				report.Statistics.MinScore,
				report.Statistics.AvgScore,
				report.Statistics.MaxScore))
		}
	}

	sb.WriteString("\nDetailed Results:\n")
	for i, result := range report.Results {
		sb.WriteString(fmt.Sprintf("\n%d. %s:\n", i+1, result.TestCase))
		if result.Error != "" {
			sb.WriteString(fmt.Sprintf("   ❌ Error: %s\n", result.Error))
		} else {
			sb.WriteString("   ✅ Success\n")
			if result.Score != nil {
				sb.WriteString(fmt.Sprintf("   Score: %.2f\n", result.Score.Value))
				if result.Score.Reason != "" {
					sb.WriteString(fmt.Sprintf("   Reason: %s\n", result.Score.Reason))
				}
			}
		}
		sb.WriteString(fmt.Sprintf("   Duration: %v\n", result.Duration))
	}

	return sb.String(), nil
}

