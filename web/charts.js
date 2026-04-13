/**
 * charts.js - Priority ranking chart rendering
 */

/**
 * Draw a horizontal bar chart for clause priority ranking
 * @param {Array} items - Array of priority items with clauseId, clauseName, omissionScore
 * @param {HTMLElement} canvas - Canvas element
 */
function drawRankingChart(items) {
    const canvas = document.getElementById('ranking-canvas');
    if (!canvas) return;

    const ctx = canvas.getContext('2d');
    const container = canvas.parentElement;

    // Set canvas size to match container
    const dpr = window.devicePixelRatio || 1;
    const rect = container.getBoundingClientRect();

    canvas.width = rect.width * dpr;
    canvas.height = rect.height * dpr;
    canvas.style.width = rect.width + 'px';
    canvas.style.height = rect.height + 'px';

    ctx.scale(dpr, dpr);

    const width = rect.width;
    const height = rect.height;
    const padding = { top: 20, right: 20, bottom: 30, left: 100 };
    const chartWidth = width - padding.left - padding.right;
    const chartHeight = height - padding.top - padding.bottom;

    // Clear canvas
    ctx.clearRect(0, 0, width, height);

    if (!items || items.length === 0) {
        ctx.fillStyle = '#5e5c64';
        ctx.font = '14px -apple-system, BlinkMacSystemFont, sans-serif';
        ctx.textAlign = 'center';
        ctx.textBaseline = 'middle';
        ctx.fillText('暂无数据', width / 2, height / 2);
        return;
    }

    const maxScore = Math.max(...items.map(i => i.omissionScore), 0.1);
    const barHeight = Math.min(22, Math.max(12, (chartHeight / items.length) - 4));

    // Draw title
    ctx.fillStyle = '#1c1c1c';
    ctx.font = 'bold 13px -apple-system, BlinkMacSystemFont, sans-serif';
    ctx.textAlign = 'left';
    ctx.textBaseline = 'top';
    ctx.fillText('条款优先级分布（遗漏概率%）', padding.left, 4);

    items.forEach((item, index) => {
        const y = padding.top + 20 + index * (barHeight + 4);
        const barWidth = (item.omissionScore / maxScore) * chartWidth;

        // Color based on risk level
        let color;
        if (item.omissionScore >= 0.7) {
            color = '#e01b24'; // High risk - red
        } else if (item.omissionScore >= 0.4) {
            color = '#f6d32d'; // Medium risk - yellow
        } else {
            color = '#33d17a'; // Low risk - green
        }

        // Draw bar background
        ctx.fillStyle = '#e8e8e8';
        ctx.fillRect(padding.left, y, chartWidth, barHeight);

        // Draw bar value
        ctx.fillStyle = color;
        ctx.fillRect(padding.left, y, Math.max(barWidth, 2), barHeight);

        // Draw label (clause ID)
        ctx.fillStyle = '#1c1c1c';
        ctx.font = '11px -apple-system, BlinkMacSystemFont, sans-serif';
        ctx.textAlign = 'right';
        ctx.textBaseline = 'middle';

        const labelX = padding.left - 6;
        const labelY = y + barHeight / 2;
        const maxLabelWidth = padding.left - 10;

        // Truncate label if too long
        let label = `${item.clauseId}`;
        const labelWidth = ctx.measureText(label).width;
        if (labelWidth > maxLabelWidth) {
            while (ctx.measureText(label + '...').width > maxLabelWidth && label.length > 0) {
                label = label.slice(0, -1);
            }
            label += '...';
        }
        ctx.fillText(label, labelX, labelY);

        // Draw percentage text
        ctx.fillStyle = '#5e5c64';
        ctx.textAlign = 'left';
        const percentText = `${(item.omissionScore * 100).toFixed(0)}%`;
        ctx.fillText(percentText, padding.left + barWidth + 4, labelY);
    });

    // Draw X axis line
    ctx.strokeStyle = '#deddda';
    ctx.lineWidth = 1;
    ctx.beginPath();
    ctx.moveTo(padding.left, height - padding.bottom + 10);
    ctx.lineTo(width - padding.right, height - padding.bottom + 10);
    ctx.stroke();

    // Draw X axis labels
    ctx.fillStyle = '#5e5c64';
    ctx.font = '10px -apple-system, BlinkMacSystemFont, sans-serif';
    ctx.textAlign = 'center';
    ctx.textBaseline = 'top';

    const xSteps = 4;
    for (let i = 0; i <= xSteps; i++) {
        const x = padding.left + (chartWidth / xSteps) * i;
        const value = (maxScore / xSteps) * i;
        ctx.fillText(`${(value * 100).toFixed(0)}%`, x, height - padding.bottom + 14);
    }
}

/**
 * Draw a simple pie chart for risk distribution
 * @param {Object} stats - Stats object with highRiskCount, mediumRiskCount, lowRiskCount
 * @param {HTMLElement} canvas - Canvas element
 */
function drawRiskPieChart(stats, canvas) {
    if (!canvas) return;

    const ctx = canvas.getContext('2d');
    const container = canvas.parentElement;
    const size = Math.min(container.clientWidth, container.clientHeight);
    const dpr = window.devicePixelRatio || 1;

    canvas.width = size * dpr;
    canvas.height = size * dpr;
    canvas.style.width = size + 'px';
    canvas.style.height = size + 'px';

    ctx.scale(dpr, dpr);

    const centerX = size / 2;
    const centerY = size / 2;
    const radius = (size / 2) - 10;

    const total = (stats.highRiskCount || 0) + (stats.mediumRiskCount || 0) + (stats.lowRiskCount || 0);

    if (total === 0) {
        ctx.fillStyle = '#5e5c64';
        ctx.font = '14px -apple-system, BlinkMacSystemFont, sans-serif';
        ctx.textAlign = 'center';
        ctx.textBaseline = 'middle';
        ctx.fillText('暂无数据', centerX, centerY);
        return;
    }

    const segments = [
        { count: stats.highRiskCount || 0, color: '#e01b24', label: '高风险' },
        { count: stats.mediumRiskCount || 0, color: '#f6d32d', label: '中风险' },
        { count: stats.lowRiskCount || 0, color: '#33d17a', label: '低风险' }
    ];

    let startAngle = -Math.PI / 2;

    segments.forEach(segment => {
        if (segment.count === 0) return;

        const sliceAngle = (segment.count / total) * Math.PI * 2;

        ctx.beginPath();
        ctx.moveTo(centerX, centerY);
        ctx.arc(centerX, centerY, radius, startAngle, startAngle + sliceAngle);
        ctx.closePath();
        ctx.fillStyle = segment.color;
        ctx.fill();

        startAngle += sliceAngle;
    });

    // Draw center text
    ctx.fillStyle = '#1c1c1c';
    ctx.font = 'bold 20px -apple-system, BlinkMacSystemFont, sans-serif';
    ctx.textAlign = 'center';
    ctx.textBaseline = 'middle';
    ctx.fillText(total, centerX, centerY);

    ctx.font = '12px -apple-system, BlinkMacSystemFont, sans-serif';
    ctx.fillStyle = '#5e5c64';
    ctx.fillText('条款总数', centerX, centerY + 18);
}

// Export for use in app.js
window.drawRankingChart = drawRankingChart;
window.drawRiskPieChart = drawRiskPieChart;