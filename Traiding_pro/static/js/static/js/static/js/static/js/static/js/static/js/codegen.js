const CodeGen = {
    init() {
        document.getElementById('codegenForm').addEventListener('submit', async (e) => {
            e.preventDefault();
            const prompt = document.getElementById('codegenPrompt').value;
            const lang = document.getElementById('codegenLang').value;

            const submitBtn = e.target.querySelector('button[type="submit"]');
            submitBtn.textContent = 'Генерация...';
            submitBtn.disabled = true;

            try {
                const resp = await fetch('/api/codegen', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({ prompt, lang })
                });
                const data = await resp.json();

                document.getElementById('codegenCode').textContent = data.code;
                document.getElementById('codegenNotes').textContent = data.notes;
                document.getElementById('codegenResult').style.display = 'block';
            } catch (err) {
                alert('Ошибка генерации кода');
            } finally {
                submitBtn.textContent = 'Сгенерировать код';
                submitBtn.disabled = false;
            }
        });
    }
};

document.addEventListener('DOMContentLoaded', () => CodeGen.init());