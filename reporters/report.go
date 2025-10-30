package reporters

import (
	"time"

	"github.com/yongPhone/agentbench/core"
)

// ============================================================================
// 报告数据结构
// ============================================================================

// BenchmarkReport 测试报告
type BenchmarkReport[Output any] struct {
	SuiteName    string                     `json:"suite_name"`
	TotalTests   int                        `json:"total_tests"`
	PassedTests  int                        `json:"passed_tests"`
	FailedTests  int                        `json:"failed_tests"`
	AverageScore float64                    `json:"average_score"`
	TotalTime    time.Duration              `json:"total_time"`
	Results      []*core.TestResult[Output] `json:"results"`
	Statistics   *Statistics                `json:"statistics,omitempty"`
}

// Statistics 统计信息
type Statistics struct {
	MinDuration time.Duration `json:"min_duration"`
	MaxDuration time.Duration `json:"max_duration"`
	AvgDuration time.Duration `json:"avg_duration"`
	P50Duration time.Duration `json:"p50_duration"`
	P90Duration time.Duration `json:"p90_duration"`
	P99Duration time.Duration `json:"p99_duration"`
	MinScore    float64       `json:"min_score"`
	MaxScore    float64       `json:"max_score"`
	AvgScore    float64       `json:"avg_score"`
	SuccessRate float64       `json:"success_rate"`
}

// Reporter 定义报告生成器接口
type Reporter[Output any] interface {
	Generate(report *BenchmarkReport[Output]) (string, error)
}

// ============================================================================
// 报告创建
// ============================================================================

// CreateBenchmarkReport 创建结构化报告
func CreateBenchmarkReport[Output any](suiteName string, results []*core.TestResult[Output]) *BenchmarkReport[Output] {
	report := &BenchmarkReport[Output]{
		SuiteName: suiteName,
		Results:   results,
	}

	report.TotalTests = len(results)
	totalScore := 0.0
	totalTime := time.Duration(0)
	scoreCount := 0

	durations := make([]time.Duration, 0, len(results))
	scores := make([]float64, 0, len(results))

	for _, result := range results {
		totalTime += result.Duration
		durations = append(durations, result.Duration)

		if result.Error == "" {
			report.PassedTests++
			if result.Score != nil {
				totalScore += result.Score.Value
				scores = append(scores, result.Score.Value)
				scoreCount++
			}
		} else {
			report.FailedTests++
		}
	}

	if scoreCount > 0 {
		report.AverageScore = totalScore / float64(scoreCount)
	}
	report.TotalTime = totalTime

	// 计算统计信息
	report.Statistics = calculateStatistics(durations, scores, report.PassedTests, report.TotalTests)

	return report
}

// calculateStatistics 计算统计信息
func calculateStatistics(durations []time.Duration, scores []float64, passed, total int) *Statistics {
	if len(durations) == 0 {
		return nil
	}

	stats := &Statistics{
		SuccessRate: float64(passed) / float64(total),
	}

	// 计算持续时间统计
	stats.MinDuration = durations[0]
	stats.MaxDuration = durations[0]
	totalDuration := time.Duration(0)

	for _, d := range durations {
		if d < stats.MinDuration {
			stats.MinDuration = d
		}
		if d > stats.MaxDuration {
			stats.MaxDuration = d
		}
		totalDuration += d
	}
	stats.AvgDuration = totalDuration / time.Duration(len(durations))

	// 计算百分位数（简化版）
	sortedDurations := make([]time.Duration, len(durations))
	copy(sortedDurations, durations)
	// 简单的冒泡排序
	for i := 0; i < len(sortedDurations); i++ {
		for j := i + 1; j < len(sortedDurations); j++ {
			if sortedDurations[i] > sortedDurations[j] {
				sortedDurations[i], sortedDurations[j] = sortedDurations[j], sortedDurations[i]
			}
		}
	}

	stats.P50Duration = sortedDurations[len(sortedDurations)*50/100]
	stats.P90Duration = sortedDurations[len(sortedDurations)*90/100]
	stats.P99Duration = sortedDurations[len(sortedDurations)*99/100]

	// 计算分数统计
	if len(scores) > 0 {
		stats.MinScore = scores[0]
		stats.MaxScore = scores[0]
		totalScore := 0.0

		for _, s := range scores {
			if s < stats.MinScore {
				stats.MinScore = s
			}
			if s > stats.MaxScore {
				stats.MaxScore = s
			}
			totalScore += s
		}
		stats.AvgScore = totalScore / float64(len(scores))
	}

	return stats
}

