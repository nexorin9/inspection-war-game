package reporter

import (
	"encoding/json"
	"strings"
)

// HTMLReporter generates HTML format evaluation reports
type HTMLReporter struct{}

// NewHTMLReporter creates a new HTMLReporter
func NewHTMLReporter() *HTMLReporter {
	return &HTMLReporter{}
}

// FormatStandaloneHTML generates a self-contained HTML report (without embed)
func FormatStandaloneHTML(report *LedgerReport) (string, error) {
	// Get risk level label
	getRiskLabel := func(score float64) string {
		switch {
		case score >= 0.7:
			return "高风险"
		case score >= 0.4:
			return "中风险"
		default:
			return "低风险"
		}
	}

	// Get risk CSS class
	getRiskClass := func(score float64) string {
		switch {
		case score >= 0.7:
			return "risk-high"
		case score >= 0.4:
			return "risk-medium"
		default:
			return "risk-low"
		}
	}

	// Build ranking rows
	var rankingRows strings.Builder
	for _, item := range report.Ranking {
		riskClass := getRiskClass(item.OmissionScore)
		riskLabel := getRiskLabel(item.OmissionScore)
		coreTag := ""
		if item.IsCore {
			coreTag = `<span class="core-tag">核心</span>`
		}
		rankingRows.WriteString(`<tr>`)
		rankingRows.WriteString(`<td>` + itoa(item.Rank) + `</td>`)
		rankingRows.WriteString(`<td>` + item.ClauseID + `</td>`)
		rankingRows.WriteString(`<td>` + item.ClauseName + coreTag + `</td>`)
		rankingRows.WriteString(`<td>` + item.Category + `</td>`)
		rankingRows.WriteString(`<td>` + formatFloat(item.OmissionScore*100) + `%</td>`)
		rankingRows.WriteString(`<td><span class="risk-tag ` + riskClass + `">` + riskLabel + `</span></td>`)
		rankingRows.WriteString(`</tr>`)
	}

	// Build remediation items
	var remediationItems strings.Builder
	for i, item := range report.Remediation {
		if i >= 10 {
			break
		}
		priorityClass := "risk-medium"
		if strings.Contains(item.Priority, "紧急") {
			priorityClass = "risk-high"
		}
		remediationItems.WriteString(`<div class="remediation-item">`)
		remediationItems.WriteString(`<div class="priority">[` + itoa(i+1) + `] ` + item.ClauseID + ` - ` + item.ClauseName + ` <span class="risk-tag ` + priorityClass + `">` + item.Priority + `</span></div>`)
		remediationItems.WriteString(`<div class="suggestion">` + item.Remediation + `</div>`)
		remediationItems.WriteString(`<div class="deadline">建议完成时间：` + item.Deadline + `</div>`)
		remediationItems.WriteString(`</div>`)
	}

	// Calculate stats
	highCount := 0
	medCount := 0
	lowCount := 0
	if report.Summary != nil {
		highCount = report.Summary.HighRiskCount
		medCount = report.Summary.MediumRiskCount
		lowCount = report.Summary.LowRiskCount
	}

	avgScore := 0.0
	if report.Summary != nil {
		avgScore = report.Summary.AvgOmissionScore
	}
	passRate := 0.0
	if report.Summary != nil {
		passRate = report.Summary.PredictedPassRate
	}
	coreCount := 0
	if report.Summary != nil {
		coreCount = report.Summary.CoreClauseCount
	}
	totalClauses := 0
	if report.Summary != nil {
		totalClauses = report.Summary.TotalClauses
	}

	// Build chart data
	chartData := map[string]int{
		"high":   highCount,
		"medium": medCount,
		"low":    lowCount,
	}
	chartJSON, _ := json.Marshal(chartData)

	// Assemble HTML
	html := `<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>评审检查场景沙盘推演报告</title>
    <script src="https://cdn.jsdelivr.net/npm/chart.js@4.4.0/dist/chart.umd.min.js"></script>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Microsoft YaHei", sans-serif; background: #f5f7fa; color: #333; line-height: 1.6; padding: 20px; }
        .container { max-width: 1200px; margin: 0 auto; background: #fff; border-radius: 8px; box-shadow: 0 2px 12px rgba(0,0,0,0.1); overflow: hidden; }
        .header { background: linear-gradient(135deg, #1a73e8 0%, #0d47a1 100%); color: #fff; padding: 30px 40px; }
        .header h1 { font-size: 24px; margin-bottom: 10px; }
        .header .subtitle { opacity: 0.9; font-size: 14px; }
        .content { padding: 30px 40px; }
        .section { margin-bottom: 30px; }
        .section-title { font-size: 18px; color: #1a73e8; border-left: 4px solid #1a73e8; padding-left: 12px; margin-bottom: 20px; }
        .info-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); gap: 15px; margin-bottom: 20px; }
        .info-card { background: #f8f9fa; border-radius: 6px; padding: 15px; border-left: 3px solid #1a73e8; }
        .info-card .label { font-size: 12px; color: #666; margin-bottom: 5px; }
        .info-card .value { font-size: 18px; font-weight: 600; color: #333; }
        .stats-row { display: flex; gap: 20px; margin-bottom: 20px; }
        .stat-box { flex: 1; text-align: center; padding: 20px; border-radius: 8px; color: #fff; }
        .stat-box.high { background: #dc3545; }
        .stat-box.medium { background: #fd7e14; }
        .stat-box.low { background: #28a745; }
        .stat-box .number { font-size: 32px; font-weight: bold; }
        .stat-box .label { font-size: 14px; opacity: 0.9; }
        .chart-container { position: relative; height: 300px; margin-bottom: 20px; }
        table { width: 100%; border-collapse: collapse; margin-bottom: 20px; }
        th, td { padding: 12px 15px; text-align: left; border-bottom: 1px solid #eee; }
        th { background: #f8f9fa; font-weight: 600; color: #333; }
        tr:hover { background: #f8f9fa; }
        .risk-tag { display: inline-block; padding: 3px 8px; border-radius: 4px; font-size: 12px; font-weight: 500; }
        .risk-high { background: #dc354520; color: #dc3545; }
        .risk-medium { background: #fd7e1420; color: #fd7e14; }
        .risk-low { background: #28a74520; color: #28a745; }
        .core-tag { display: inline-block; background: #1a73e8; color: #fff; padding: 2px 6px; border-radius: 3px; font-size: 10px; margin-left: 5px; }
        .remediation-item { background: #f8f9fa; border-radius: 6px; padding: 15px; margin-bottom: 10px; border-left: 4px solid #1a73e8; }
        .remediation-item .priority { font-weight: 600; color: #1a73e8; margin-bottom: 5px; }
        .remediation-item .suggestion { color: #666; font-size: 14px; }
        .remediation-item .deadline { color: #999; font-size: 12px; margin-top: 5px; }
        .footer { background: #f8f9fa; padding: 20px 40px; text-align: center; color: #666; font-size: 12px; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>评审检查场景沙盘推演报告</h1>
            <div class="subtitle">Inspection War Game Report</div>
        </div>
        <div class="content">
            <div class="section">
                <div class="section-title">报告信息</div>
                <div class="info-grid">
                    <div class="info-card">
                        <div class="label">场景编号</div>
                        <div class="value">` + report.ScenarioID + `</div>
                    </div>
                    <div class="info-card">
                        <div class="label">场景名称</div>
                        <div class="value">` + report.ScenarioName + `</div>
                    </div>
                    <div class="info-card">
                        <div class="label">检查类型</div>
                        <div class="value">` + string(report.InspectionType) + `</div>
                    </div>
                    <div class="info-card">
                        <div class="label">时间限制</div>
                        <div class="value">` + itoa(report.Duration) + ` 分钟</div>
                    </div>
                </div>
            </div>
            <div class="section">
                <div class="section-title">统计摘要</div>
                <div class="stats-row">
                    <div class="stat-box high"><div class="number">` + itoa(highCount) + `</div><div class="label">高风险条款</div></div>
                    <div class="stat-box medium"><div class="number">` + itoa(medCount) + `</div><div class="label">中风险条款</div></div>
                    <div class="stat-box low"><div class="number">` + itoa(lowCount) + `</div><div class="label">低风险条款</div></div>
                </div>
                <div class="info-grid">
                    <div class="info-card">
                        <div class="label">涉及条款总数</div>
                        <div class="value">` + itoa(totalClauses) + `</div>
                    </div>
                    <div class="info-card">
                        <div class="label">核心条款数</div>
                        <div class="value">` + itoa(coreCount) + `</div>
                    </div>
                    <div class="info-card">
                        <div class="label">平均遗漏概率</div>
                        <div class="value">` + formatFloat(avgScore*100) + `%</div>
                    </div>
                    <div class="info-card">
                        <div class="label">预测通过率</div>
                        <div class="value">` + formatFloat(passRate*100) + `%</div>
                    </div>
                </div>
            </div>
            <div class="section">
                <div class="section-title">风险分布</div>
                <div class="chart-container">
                    <canvas id="riskChart"></canvas>
                </div>
            </div>
            <div class="section">
                <div class="section-title">条款优先级排行榜</div>
                <table>
                    <thead><tr><th>排名</th><th>条款ID</th><th>条款名称</th><th>类别</th><th>遗漏概率</th><th>风险等级</th></tr></thead>
                    <tbody>` + rankingRows.String() + `</tbody>
                </table>
            </div>
            <div class="section">
                <div class="section-title">优先整改清单</div>
                <div id="remediation-list">` + remediationItems.String() + `</div>
            </div>
        </div>
        <div class="footer">
            <p>本报告由评审检查场景沙盘推演器自动生成</p>
        </div>
    </div>
    <script>
        var chartData = ` + string(chartJSON) + `;
        var ctx = document.getElementById('riskChart').getContext('2d');
        new Chart(ctx, {
            type: 'doughnut',
            data: {
                labels: ['高风险', '中风险', '低风险'],
                datasets: [{
                    data: [chartData.high || 0, chartData.medium || 0, chartData.low || 0],
                    backgroundColor: ['#dc3545', '#fd7e14', '#28a745']
                }]
            },
            options: { responsive: true, maintainAspectRatio: false, plugins: { legend: { position: 'bottom' } } }
        });
    </script>
</body>
</html>`

	return html, nil
}

// itoa converts int to string
func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var buf [20]byte
	pos := len(buf)
	for i > 0 {
		pos--
		buf[pos] = byte('0' + i%10)
		i /= 10
	}
	return string(buf[pos:])
}

// formatFloat formats float to string with 1 decimal place
func formatFloat(f float64) string {
	integer := int(f)
	decimal := int((f - float64(integer)) * 10)
	if decimal == 0 {
		return itoa(integer)
	}
	return itoa(integer) + "." + itoa(decimal)
}
