const Dashboard = {
    async load() {
        await this.loadDailyPlan();
        await this.loadSignalsPreview();
    },

    async loadDailyPlan() {
        try {
            const resp = await fetch('/api/daily-plan');
            const data = await resp.json();
            const container = document.getElementById('dailyPlanContent');
            container.innerHTML = `
                <p><strong>📅 ${data.date}</strong></p>
                <ul style="list-style:none;padding:0;">
                    ${data.tasks.map(t => `
                        <li style="padding:4px 0;border-bottom:1px solid #1e3a5f;">
                            <span style="color:#4fc3f7;font-weight:600;">${t.time}</span> — ${t.task}
                        </li>
                    `).join('')}
                </ul>
            `;
            document.getElementById('tipOfDay').textContent = data.tip;
        } catch (err) {
            document.getElementById('dailyPlanContent').innerHTML = '<p class="muted">Загрузка... проверьте соединение</p>';
        }
    },

    async loadSignalsPreview() {
        try {
            const resp = await fetch('/api/signals');
            const signals = await resp.json();
            const container = document.getElementById('signalsPreview');
            container.innerHTML = signals.slice(0, 3).map(s => `
                <div class="signal-item signal-${s.action.toLowerCase()}" style="margin-bottom:4px;padding:8px;">
                    <div>
                        <span class="signal-pair" style="font-size:14px;">${s.pair}</span>
                        <span class="signal-details">$${s.entry}</span>
                    </div>
                    <span class="signal-action" style="font-size:13px;">${s.action}</span>
                </div>
            `).join('');
        } catch (err) {
            container.innerHTML = '<p class="muted">Ошибка загрузки</p>';
        }
    }
};

window.Dashboard = Dashboard;