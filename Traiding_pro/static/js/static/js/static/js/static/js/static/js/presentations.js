const Presentations = {
    init() {
        document.getElementById('presentationForm').addEventListener('submit', async (e) => {
            e.preventDefault();
            const topic = document.getElementById('presentationTopic').value;

            try {
                const resp = await fetch('/api/presentation', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({ topic })
                });
                const pres = await resp.json();

                document.getElementById('presTitle').textContent = pres.title;
                const container = document.getElementById('presSlides');
                container.innerHTML = pres.slides.map((slide, i) => `
                    <div class="slide-card">
                        <h3>Слайд ${i + 1}</h3>
                        <p>${slide.replace(/\n/g, '<br>')}</p>
                    </div>
                `).join('');
                document.getElementById('presentationResult').style.display = 'block';
            } catch (err) {
                alert('Ошибка генерации презентации');
            }
        });
    }
};

document.addEventListener('DOMContentLoaded', () => Presentations.init());