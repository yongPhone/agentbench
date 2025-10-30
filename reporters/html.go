package reporters

import (
	"html/template"
	"strings"
)

// ============================================================================
// HTML 报告生成器
// ============================================================================

// HTMLReporter HTML 格式报告生成器
type HTMLReporter[Output any] struct {
	template *template.Template
}

// NewHTMLReporter 创建 HTML 报告生成器
func NewHTMLReporter[Output any]() *HTMLReporter[Output] {
	tmpl := template.Must(template.New("report").Parse(htmlTemplate))
	return &HTMLReporter[Output]{template: tmpl}
}

// Generate 生成 HTML 报告
func (r *HTMLReporter[Output]) Generate(report *BenchmarkReport[Output]) (string, error) {
	var sb strings.Builder
	err := r.template.Execute(&sb, report)
	if err != nil {
		return "", err
	}
	return sb.String(), nil
}

const htmlTemplate = `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Test Report - {{.SuiteName}}</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, Cantarell, sans-serif; background: #f5f5f5; padding: 20px; }
        .container { max-width: 1200px; margin: 0 auto; background: white; border-radius: 8px; box-shadow: 0 2px 8px rgba(0,0,0,0.1); overflow: hidden; }
        .header { background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); color: white; padding: 30px; }
        .header h1 { font-size: 28px; margin-bottom: 10px; }
        .header .subtitle { opacity: 0.9; }
        .overview { display: grid; grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); gap: 20px; padding: 30px; background: #f9fafb; border-bottom: 1px solid #e5e7eb; }
        .metric { text-align: center; }
        .metric .value { font-size: 32px; font-weight: bold; color: #1f2937; margin-bottom: 5px; }
        .metric .label { color: #6b7280; font-size: 14px; }
        .metric.passed .value { color: #10b981; }
        .metric.failed .value { color: #ef4444; }
        .statistics { padding: 30px; border-bottom: 1px solid #e5e7eb; }
        .statistics h2 { margin-bottom: 20px; color: #1f2937; }
        .stats-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(250px, 1fr)); gap: 15px; }
        .stat-item { padding: 15px; background: #f9fafb; border-radius: 6px; border-left: 4px solid #667eea; }
        .stat-item .stat-label { font-size: 14px; color: #6b7280; margin-bottom: 5px; }
        .stat-item .stat-value { font-size: 20px; font-weight: 600; color: #1f2937; }
        .results { padding: 30px; }
        .results h2 { margin-bottom: 20px; color: #1f2937; }
        .test-result { margin-bottom: 20px; padding: 20px; border-radius: 6px; border: 1px solid #e5e7eb; }
        .test-result.passed { background: #f0fdf4; border-color: #86efac; }
        .test-result.failed { background: #fef2f2; border-color: #fca5a5; }
        .test-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 15px; }
        .test-name { font-size: 18px; font-weight: 600; color: #1f2937; }
        .test-status { padding: 4px 12px; border-radius: 12px; font-size: 14px; font-weight: 500; }
        .test-status.passed { background: #10b981; color: white; }
        .test-status.failed { background: #ef4444; color: white; }
        .test-details { display: grid; grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); gap: 15px; }
        .detail-item { padding: 10px; background: white; border-radius: 4px; }
        .detail-label { font-size: 12px; color: #6b7280; margin-bottom: 5px; }
        .detail-value { font-size: 14px; color: #1f2937; font-weight: 500; }
        .error-message { margin-top: 10px; padding: 10px; background: white; border-radius: 4px; color: #dc2626; font-family: monospace; font-size: 13px; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>{{.SuiteName}}</h1>
            <div class="subtitle">Test Execution Report</div>
        </div>
        
        <div class="overview">
            <div class="metric">
                <div class="value">{{.TotalTests}}</div>
                <div class="label">Total Tests</div>
            </div>
            <div class="metric passed">
                <div class="value">{{.PassedTests}}</div>
                <div class="label">Passed</div>
            </div>
            <div class="metric failed">
                <div class="value">{{.FailedTests}}</div>
                <div class="label">Failed</div>
            </div>
            <div class="metric">
                <div class="value">{{printf "%.2f" .AverageScore}}</div>
                <div class="label">Average Score</div>
            </div>
            <div class="metric">
                <div class="value">{{.TotalTime}}</div>
                <div class="label">Total Time</div>
            </div>
        </div>

        {{if .Statistics}}
        <div class="statistics">
            <h2>Statistics</h2>
            <div class="stats-grid">
                <div class="stat-item">
                    <div class="stat-label">Success Rate</div>
                    <div class="stat-value">{{printf "%.2f%%" (index (index . "Statistics") "SuccessRate" | mul 100)}}</div>
                </div>
                <div class="stat-item">
                    <div class="stat-label">P50 Duration</div>
                    <div class="stat-value">{{.Statistics.P50Duration}}</div>
                </div>
                <div class="stat-item">
                    <div class="stat-label">P90 Duration</div>
                    <div class="stat-value">{{.Statistics.P90Duration}}</div>
                </div>
                <div class="stat-item">
                    <div class="stat-label">P99 Duration</div>
                    <div class="stat-value">{{.Statistics.P99Duration}}</div>
                </div>
            </div>
        </div>
        {{end}}

        <div class="results">
            <h2>Test Results</h2>
            {{range $index, $result := .Results}}
            <div class="test-result {{if eq $result.Error ""}}passed{{else}}failed{{end}}">
                <div class="test-header">
                    <div class="test-name">{{$result.TestCase}}</div>
                    <div class="test-status {{if eq $result.Error ""}}passed{{else}}failed{{end}}">
                        {{if eq $result.Error ""}}✅ PASS{{else}}❌ FAIL{{end}}
                    </div>
                </div>
                <div class="test-details">
                    {{if $result.Score}}
                    <div class="detail-item">
                        <div class="detail-label">Score</div>
                        <div class="detail-value">{{printf "%.2f" $result.Score.Value}}</div>
                    </div>
                    {{end}}
                    <div class="detail-item">
                        <div class="detail-label">Duration</div>
                        <div class="detail-value">{{$result.Duration}}</div>
                    </div>
                    <div class="detail-item">
                        <div class="detail-label">Timestamp</div>
                        <div class="detail-value">{{$result.Timestamp.Format "2006-01-02 15:04:05"}}</div>
                    </div>
                </div>
                {{if $result.Error}}
                <div class="error-message">{{$result.Error}}</div>
                {{else if and $result.Score $result.Score.Reason}}
                <div class="detail-item" style="margin-top: 10px;">
                    <div class="detail-label">Reason</div>
                    <div class="detail-value">{{$result.Score.Reason}}</div>
                </div>
                {{end}}
            </div>
            {{end}}
        </div>
    </div>
</body>
</html>
`

func mul(a, b float64) float64 {
	return a * b
}

func init() {
	// 注册自定义函数
	template.Must(template.New("").Funcs(template.FuncMap{
		"mul": mul,
	}).Parse(""))
}
