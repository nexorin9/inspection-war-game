// ===== State =====
let currentClauses = [];
let currentResults = null;
let currentConfig = null;

// ===== API Functions =====
async function fetchClauses() {
    try {
        const response = await fetch('/api/clauses');
        const data = await response.json();
        return data.clauses || [];
    } catch (error) {
        console.error('Failed to fetch clauses:', error);
        return [];
    }
}

async function runSimulation(config) {
    try {
        const response = await fetch('/api/simulate', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(config)
        });
        const data = await response.json();
        return data;
    } catch (error) {
        console.error('Failed to run simulation:', error);
        return null;
    }
}

// ===== Rendering Functions =====
function getRiskClass(score) {
    if (score >= 0.7) return 'risk-high';
    if (score >= 0.4) return 'risk-medium';
    return 'risk-low';
}

function getRiskLabel(score) {
    if (score >= 0.7) return '高风险';
    if (score >= 0.4) return '中风险';
    return '低风险';
}

function renderClausesTable(clauses) {
    const tbody = document.getElementById('clauses-tbody');
    if (!clauses || clauses.length === 0) {
        tbody.innerHTML = '<tr><td colspan="5" class="loading">暂无数据</td></tr>';
        return;
    }

    tbody.innerHTML = clauses.map(clause => {
        const riskClass = getRiskClass(1 - clause.historyRate);
        const riskLabel = getRiskLabel(1 - clause.historyRate);
        const coreTag = clause.isCore ? '<span class="risk-badge" style="background:#e01b24;color:white;margin-left:4px;">核心</span>' : '';

        return `
            <tr>
                <td>${escapeHtml(clause.id)}</td>
                <td>${escapeHtml(clause.name)}${coreTag}</td>
                <td>${escapeHtml(clause.category)}</td>
                <td>${escapeHtml(clause.chapter)}</td>
                <td><span class="risk-badge ${riskClass}">${riskLabel}</span></td>
            </tr>
        `;
    }).join('');
}

function renderRankingTable(items) {
    const tbody = document.getElementById('ranking-tbody');
    if (!items || items.length === 0) {
        tbody.innerHTML = '<tr><td colspan="5" class="loading">暂无数据</td></tr>';
        return;
    }

    // Sort by omission score descending
    const sorted = [...items].sort((a, b) => b.omissionScore - a.omissionScore);

    tbody.innerHTML = sorted.map((item, index) => {
        const riskClass = getRiskClass(item.omissionScore);
        const riskLabel = getRiskLabel(item.omissionScore);

        return `
            <tr>
                <td>${index + 1}</td>
                <td>${escapeHtml(item.clauseId)}</td>
                <td>${escapeHtml(item.clauseName)}</td>
                <td>${(item.omissionScore * 100).toFixed(0)}%</td>
                <td><span class="risk-badge ${riskClass}">${riskLabel}</span></td>
            </tr>
        `;
    }).join('');

    // Draw chart
    drawRankingChart(sorted.slice(0, 15));
}

function renderRemediationList(items) {
    const container = document.getElementById('remediation-list');
    if (!items || items.length === 0) {
        container.innerHTML = '<div class="loading">暂无整改建议</div>';
        return;
    }

    // Sort by omission score descending and take top 10
    const sorted = [...items].sort((a, b) => b.omissionScore - a.omissionScore).slice(0, 10);

    container.innerHTML = sorted.map((item, index) => {
        const priorityClass = item.isCore ? 'core' : (item.omissionScore >= 0.7 ? '' : 'medium');
        const priorityLabel = item.isCore ? '紧急优先' : (item.omissionScore >= 0.7 ? '高优先级' : '中优先级');

        return `
            <div class="remediation-item ${priorityClass}">
                <div class="remediation-header">
                    <span class="remediation-priority ${priorityClass}">${priorityLabel}</span>
                    <span class="remediation-clause">${escapeHtml(item.clauseId)} - ${escapeHtml(item.clauseName)}</span>
                </div>
                <div class="remediation-suggestion">${escapeHtml(item.remediation)}</div>
            </div>
        `;
    }).join('');
}

function renderScenarios(scenarios) {
    const container = document.getElementById('scenarios-list');
    if (!scenarios || scenarios.length === 0) {
        container.innerHTML = '<div class="loading">暂无场景数据</div>';
        return;
    }

    container.innerHTML = scenarios.map(s => `
        <div class="scenario-item">
            <div class="scenario-type">${escapeHtml(s.type)}</div>
            <div class="scenario-name">${escapeHtml(s.name)}</div>
            <div class="scenario-meta">
                <span>涉及条款: ${s.clauseCount || 0}条</span>
                <span>预计时长: ${s.estimatedMinutes || 30}分钟</span>
            </div>
        </div>
    `).join('');
}

function renderStats(stats) {
    if (!stats) return;

    document.getElementById('high-risk-count').textContent = stats.highRiskCount || 0;
    document.getElementById('medium-risk-count').textContent = stats.mediumRiskCount || 0;
    document.getElementById('low-risk-count').textContent = stats.lowRiskCount || 0;
    document.getElementById('predicted-pass').textContent = ((stats.predictedPassRate || 0) * 100).toFixed(0) + '%';
}

function renderResults(data) {
    if (!data || !data.results || data.results.length === 0) {
        alert('模拟结果为空');
        return;
    }

    currentResults = data;
    currentConfig = data.config;

    // Show results section
    document.getElementById('results-section').style.display = 'block';

    // Aggregate stats from all results
    let totalHigh = 0, totalMed = 0, totalLow = 0;
    let allPriorityItems = [];

    data.results.forEach(result => {
        if (result.report && result.report.stats) {
            const s = result.report.stats;
            totalHigh += s.highRiskCount || 0;
            totalMed += s.mediumRiskCount || 0;
            totalLow += s.lowRiskCount || 0;
        }
        if (result.report && result.report.clauseRanking) {
            allPriorityItems.push(...result.report.clauseRanking);
        }
    });

    const combinedStats = {
        highRiskCount: totalHigh,
        mediumRiskCount: totalMed,
        lowRiskCount: totalLow,
        predictedPassRate: data.results.length > 0 ? (data.results[0].report?.stats?.predictedPassRate || 0.8) : 0.8
    };

    renderStats(combinedStats);
    renderRankingTable(allPriorityItems);
    renderRemediationList(allPriorityItems);
    renderScenarios(data.scenarios || []);

    // Scroll to results
    document.getElementById('results-section').scrollIntoView({ behavior: 'smooth' });
}

// ===== Chart Drawing =====
function drawRankingChart(items) {
    const canvas = document.getElementById('ranking-canvas');
    if (!canvas) return;

    const ctx = canvas.getContext('2d');
    const container = canvas.parentElement;

    // Set canvas size
    canvas.width = container.clientWidth;
    canvas.height = container.clientHeight;

    const width = canvas.width;
    const height = canvas.height;
    const padding = { top: 20, right: 20, bottom: 40, left: 120 };
    const chartWidth = width - padding.left - padding.right;
    const chartHeight = height - padding.top - padding.bottom;

    // Clear canvas
    ctx.clearRect(0, 0, width, height);

    if (!items || items.length === 0) return;

    const maxScore = Math.max(...items.map(i => i.omissionScore), 0.1);
    const barHeight = Math.min(20, chartHeight / items.length - 4);

    items.forEach((item, index) => {
        const y = padding.top + index * (barHeight + 4);
        const barWidth = (item.omissionScore / maxScore) * chartWidth;

        // Bar color based on risk level
        let color;
        if (item.omissionScore >= 0.7) {
            color = '#e01b24';
        } else if (item.omissionScore >= 0.4) {
            color = '#f6d32d';
        } else {
            color = '#33d17a';
        }

        // Draw bar
        ctx.fillStyle = color;
        ctx.fillRect(padding.left, y, barWidth, barHeight);

        // Draw label
        ctx.fillStyle = '#1c1c1c';
        ctx.font = '11px -apple-system, BlinkMacSystemFont, sans-serif';
        ctx.textAlign = 'right';
        ctx.textBaseline = 'middle';
        const label = `${item.clauseId} (${(item.omissionScore * 100).toFixed(0)}%)`;
        ctx.fillText(label, padding.left - 8, y + barHeight / 2);

        // Draw percentage text
        ctx.fillStyle = '#5e5c64';
        ctx.textAlign = 'left';
        ctx.fillText(`${(item.omissionScore * 100).toFixed(0)}%`, padding.left + barWidth + 4, y + barHeight / 2);
    });
}

// ===== Filter Functions =====
function applyClausesFilter() {
    const chapterFilter = document.getElementById('chapter-filter').value;
    const categoryFilter = document.getElementById('category-filter').value;
    const coreOnly = document.getElementById('core-filter').checked;

    let filtered = [...currentClauses];

    if (chapterFilter) {
        filtered = filtered.filter(c => c.chapter === chapterFilter);
    }

    if (categoryFilter) {
        filtered = filtered.filter(c => c.category === categoryFilter);
    }

    if (coreOnly) {
        filtered = filtered.filter(c => c.isCore);
    }

    renderClausesTable(filtered);
}

// ===== Export Functions =====
function exportHTML() {
    if (!currentResults) {
        alert('请先运行模拟');
        return;
    }

    const report = currentResults.results[0]?.report;
    if (!report) {
        alert('报告数据无效');
        return;
    }

    const html = generateHTMLReport(currentResults.config, report);
    downloadFile(html, 'inspection-report.html', 'text/html');
}

function exportJSON() {
    if (!currentResults) {
        alert('请先运行模拟');
        return;
    }

    const json = JSON.stringify(currentResults, null, 2);
    downloadFile(json, 'inspection-data.json', 'application/json');
}

function generateHTMLReport(config, report) {
    const stats = report.stats || {};
    const ranking = report.clauseRanking || [];

    return `<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>评审检查评估报告</title>
    <style>
        body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif; max-width: 1000px; margin: 0 auto; padding: 20px; }
        h1 { color: #1a5fb4; border-bottom: 2px solid #1a5fb4; padding-bottom: 10px; }
        h2 { color: #1a5fb4; margin-top: 30px; }
        .stats { display: grid; grid-template-columns: repeat(4, 1fr); gap: 16px; margin: 20px 0; }
        .stat { background: #f8f7f5; padding: 16px; border-radius: 8px; text-align: center; }
        .stat-value { font-size: 28px; font-weight: bold; }
        .stat-label { font-size: 13px; color: #5e5c64; }
        .high { color: #e01b24; } .medium { color: #a36d00; } .low { color: #1b5e20; }
        table { width: 100%; border-collapse: collapse; margin: 16px 0; }
        th, td { padding: 10px 12px; border: 1px solid #deddda; text-align: left; }
        th { background: #f8f7f5; font-weight: 600; }
        tr:hover { background: #f8f7f5; }
        .risk-badge { padding: 2px 8px; border-radius: 4px; font-size: 12px; }
        .risk-high { background: #fce0d9; color: #e01b24; }
        .risk-medium { background: #fff0c7; color: #a36d00; }
        .risk-low { background: #e5f0db; color: #1b5e20; }
        .footer { margin-top: 40px; text-align: center; color: #5e5c64; font-size: 13px; }
    </style>
</head>
<body>
    <h1>评审检查评估报告</h1>
    <p><strong>检查类型：</strong>${escapeHtml(config?.type || '等级评审')}</p>
    <p><strong>时间限制：</strong>${config?.duration || 120} 分钟</p>
    <p><strong>随机种子：</strong>${config?.seed || 42}</p>
    <p><strong>生成时间：</strong>${new Date().toLocaleString('zh-CN')}</p>

    <h2>统计摘要</h2>
    <div class="stats">
        <div class="stat"><div class="stat-value high">${stats.highRiskCount || 0}</div><div class="stat-label">高风险条款</div></div>
        <div class="stat"><div class="stat-value medium">${stats.mediumRiskCount || 0}</div><div class="stat-label">中风险条款</div></div>
        <div class="stat"><div class="stat-value low">${stats.lowRiskCount || 0}</div><div class="stat-label">低风险条款</div></div>
        <div class="stat"><div class="stat-value">${((stats.predictedPassRate || 0.8) * 100).toFixed(0)}%</div><div class="stat-label">预测通过率</div></div>
    </div>

    <h2>条款优先级排行</h2>
    <table>
        <thead><tr><th>排名</th><th>条款ID</th><th>条款名称</th><th>遗漏概率</th><th>风险等级</th></tr></thead>
        <tbody>
            ${ranking.slice(0, 20).map((item, i) => {
                const riskClass = item.omissionScore >= 0.7 ? 'risk-high' : (item.omissionScore >= 0.4 ? 'risk-medium' : 'risk-low');
                const riskLabel = item.omissionScore >= 0.7 ? '高风险' : (item.omissionScore >= 0.4 ? '中风险' : '低风险');
                return `<tr><td>${i + 1}</td><td>${escapeHtml(item.clauseId)}</td><td>${escapeHtml(item.clauseName)}</td><td>${(item.omissionScore * 100).toFixed(0)}%</td><td><span class="risk-badge ${riskClass}">${riskLabel}</span></td></tr>`;
            }).join('')}
        </tbody>
    </table>

    <div class="footer">
        <p>评审检查场景沙盘推演器 | 仅供演练使用</p>
    </div>
</body>
</html>`;
}

function downloadFile(content, filename, mimeType) {
    const blob = new Blob([content], { type: mimeType });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = filename;
    document.body.appendChild(a);
    a.click();
    document.body.removeChild(a);
    URL.revokeObjectURL(url);
}

// ===== Utility Functions =====
function escapeHtml(text) {
    if (!text) return '';
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}

// ===== Event Handlers =====
async function handleStartSimulate() {
    const type = document.getElementById('inspection-type').value;
    const duration = parseInt(document.getElementById('duration').value) || 120;
    const seed = parseInt(document.getElementById('seed').value) || 42;

    const config = {
        type: type,
        duration: duration,
        seed: seed
    };

    // Show loading state
    const btn = document.getElementById('start-simulate');
    btn.disabled = true;
    btn.textContent = '模拟中...';

    try {
        const data = await runSimulation(config);
        if (data) {
            renderResults(data);
        } else {
            alert('模拟失败，请检查控制台');
        }
    } catch (error) {
        console.error('Simulation error:', error);
        alert('模拟失败: ' + error.message);
    } finally {
        btn.disabled = false;
        btn.textContent = '开始模拟';
    }
}

function handleClearResults() {
    currentResults = null;
    currentConfig = null;
    document.getElementById('results-section').style.display = 'none';
}

// ===== Initialization =====
async function init() {
    // Load clauses
    currentClauses = await fetchClauses();
    renderClausesTable(currentClauses);

    // Setup event listeners
    document.getElementById('start-simulate').addEventListener('click', handleStartSimulate);
    document.getElementById('clear-results').addEventListener('click', handleClearResults);
    document.getElementById('export-html').addEventListener('click', exportHTML);
    document.getElementById('export-json').addEventListener('click', exportJSON);

    // Filter listeners
    document.getElementById('chapter-filter').addEventListener('change', applyClausesFilter);
    document.getElementById('category-filter').addEventListener('change', applyClausesFilter);
    document.getElementById('core-filter').addEventListener('change', applyClausesFilter);

    // Handle window resize for chart
    let resizeTimeout;
    window.addEventListener('resize', () => {
        clearTimeout(resizeTimeout);
        resizeTimeout = setTimeout(() => {
            if (currentResults) {
                const items = currentResults.results?.[0]?.report?.clauseRanking || [];
                drawRankingChart(items.slice(0, 15));
            }
        }, 200);
    });
}

// Start app when DOM is ready
document.addEventListener('DOMContentLoaded', init);