const Languages = {
    currentLang: 'english',

    async load() {
        this.setupLanguageButtons();
        this.setupTranslate();
        await this.loadLessons();
    },

    setupLanguageButtons() {
        document.querySelectorAll('.btn-lang').forEach(btn => {
            btn.addEventListener('click', () => {
                document.querySelectorAll('.btn-lang').forEach(b => b.classList.remove('active'));
                btn.classList.add('active');
                this.currentLang = btn.dataset.lang;
                this.loadLessons();
            });
        });
    },

    async loadLessons() {
        try {
            const resp = await fetch(`/api/lang-lessons?lang=${this.currentLang}`);
            const lessons = await resp.json();
            const container = document.getElementById('langLessonContent');
            container.innerHTML = `
                <h3>📖 Уроки ${this.currentLang}</h3>
                ${lessons.map(l => `
                    <div class="lesson-item">
                        <strong>${l.title}</strong><br>
                        <span style="color:#4fc3f7">${l.text}</span><br>
                        <span class="muted">${l.translation}</span>
                    </div>
                `).join('')}
            `;
        } catch (err) {
            document.getElementById('langLessonContent').innerHTML = '<p class="muted">Ошибка загрузки уроков</p>';
        }
    },

    setupTranslate() {
        document.getElementById('translateForm').addEventListener('submit', async (e) => {
            e.preventDefault();
            const text = document.getElementById('translateText').value;
            const from = document.getElementById('translateFrom').value;
            const to = document.getElementById('translateTo').value;

            try {
                const resp = await fetch('/api/translate', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({ text, from, to })
                });
                const data = await resp.json();
                document.getElementById('translateResult').innerHTML = `
                    <strong>Оригинал:</strong> ${data.original}<br>
                    <strong>Перевод:</strong> ${data.translated}<br>
                    <em class="muted">${data.note}</em>
                `;
            } catch (err) {
                document.getElementById('translateResult').innerHTML = '<p class="muted">Ошибка перевода</p>';
            }
        });
    }
};

window.Languages = Languages;