package reporters

import (
	"fmt"
	"strings"
)

// ============================================================================
// Markdown 报告生成器
// ============================================================================

// MarkdownReporter Markdown 格式报告生成器
type MarkdownReporter[Output any] struct{}

// NewMarkdownReporter 创建 Markdown 报告生成器
func NewMarkdownReporter[Output any]() *MarkdownReporter[Output] {
	return &MarkdownReporter[Output]{}
}

// Generate 生成 Markdown 报告
func (r *MarkdownReporter[Output]) Generate(report *BenchmarkReport[Output]) (string, error) {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("# Test Suite: %s\n\n", report.SuiteName))

	// 概览表格
	sb.WriteString("## Overview\n\n")
	sb.WriteString("| Metric | Value |\n")
	sb.WriteString("|--------|-------|\n")
	sb.WriteString(fmt.Sprintf("| Total Tests | %d |\n", report.TotalTests))
	sb.WriteString(fmt.Sprintf("| Passed | %d |\n", report.PassedTests))
	sb.WriteString(fmt.Sprintf("| Failed | %d |\n", report.FailedTests))
	sb.WriteString(fmt.Sprintf("| Average Score | %.2f |\n", report.AverageScore))
	sb.WriteString(fmt.Sprintf("| Total Time | %v |\n", report.TotalTime))

	// 统计信息
	if report.Statistics != nil {
		sb.WriteString("\n## Statistics\n\n")
		sb.WriteString("| Metric | Value |\n")
		sb.WriteString("|--------|-------|\n")
		sb.WriteString(fmt.Sprintf("| Success Rate | %.2f%% |\n", report.Statistics.SuccessRate*100))
		sb.WriteString(fmt.Sprintf("| Min Duration | %v |\n", report.Statistics.MinDuration))
		sb.WriteString(fmt.Sprintf("| Avg Duration | %v |\n", report.Statistics.AvgDuration))
		sb.WriteString(fmt.Sprintf("| Max Duration | %v |\n", report.Statistics.MaxDuration))
		sb.WriteString(fmt.Sprintf("| P50 Duration | %v |\n", report.Statistics.P50Duration))
		sb.WriteString(fmt.Sprintf("| P90 Duration | %v |\n", report.Statistics.P90Duration))
		sb.WriteString(fmt.Sprintf("| P99 Duration | %v |\n", report.Statistics.P99Duration))
		if report.Statistics.AvgScore > 0 {
			sb.WriteString(fmt.Sprintf("| Min Score | %.2f |\n", report.Statistics.MinScore))
			sb.WriteString(fmt.Sprintf("| Avg Score | %.2f |\n", report.Statistics.AvgScore))
			sb.WriteString(fmt.Sprintf("| Max Score | %.2f |\n", report.Statistics.MaxScore))
		}
	}

	// 详细结果
	sb.WriteString("\n## Test Results\n\n")
	for i, result := range report.Results {
		status := "✅ PASS"
		if result.Error != "" {
			status = "❌ FAIL"
		}

		sb.WriteString(fmt.Sprintf("### %d. %s %s\n\n", i+1, result.TestCase, status))

		if result.Error != "" {
			sb.WriteString(fmt.Sprintf("**Error:** %s\n\n", result.Error))
		} else if result.Score != nil {
			sb.WriteString(fmt.Sprintf("- **Score:** %.2f\n", result.Score.Value))
			if result.Score.Reason != "" {
				sb.WriteString(fmt.Sprintf("- **Reason:** %s\n", result.Score.Reason))
			}
			sb.WriteString("\n")
		}
		sb.WriteString(fmt.Sprintf("- **Duration:** %v\n", result.Duration))
		sb.WriteString(fmt.Sprintf("- **Timestamp:** %s\n\n", result.Timestamp.Format("2006-01-02 15:04:05")))
	}

	return sb.String(), nil
}

