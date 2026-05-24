const Trading = {
    currentLevel: 'all',

    async load() {
        await this.loadSignals();
        await this.loadLessons();
        this.setupFilters();
    },

    async loadSignals() {
        try {
            const resp = await fetch('/api/signals');
            const signals = await resp.json();
            const container = document.getElementById('signalsList');
            container.innerHTML = signals.map(s => `
                <div class="signal-item signal-${s.action.toLowerCase()}">
                    <div>
                        <div class="signal-pair">${s.pair}</div>
                        <div class="signal-details">Entry: $${s.entry} | Target: $${s.target} | Stop: $${s.stop}</div>
                    </div>
                    <div class="signal-action">${s.action}</div>
                </div>
            `).join('');
        } catch (err) {
            document.getElementById('signalsList').innerHTML = '<p class="muted">Ошибка загрузки сигналов</p>';
        }
    },

    async loadLessons() {
        try {
            const resp = await fetch(`/api/lessons${this.currentLevel !== 'all' ? '?level=' + this.currentLevel : ''}`);
            const lessons = await resp.json();
            const container = document.getElementById('lessonsList');
            container.innerHTML = lessons.map(l => `
                <div class="lesson-item" onclick="Trading.showLesson('${l.title}', '${l.content.replace(/'/g, "\\'")}')">
                    ${l.title}
                    <span class="level-tag">${l.level}</span>
                </div>
            `).join('');
        } catch (err) {
            document.getElementById('lessonsList').innerHTML = '<p class="muted">Ошибка загрузки уроков</p>';
        }
    },

    showLesson(title, content) {
        document.getElementById('lessonContent').innerHTML = `
            <h3>${title}</h3>
            <p>${content}</p>
        `;
    },

    setupFilters() {
        document.querySelectorAll('.btn-filter').forEach(btn => {
            btn.addEventListener('click', () => {
                document.querySelectorAll('.btn-filter').forEach(b => b.classList.remove('active'));
                btn.classList.add('active');
                this.currentLevel = btn.dataset.level;
                this.loadLessons();
            });
        });
    }
};

window.Trading = Trading;