const App = {
    currentPage: 'dashboard',
    isAuthenticated: false,
    currentUser: null,
    isPremium: false,

    init() {
        this.setupNavigation();
        this.setupAuth();
        this.loadPage('dashboard');

        // Проверяем сохранённую сессию
        const saved = localStorage.getItem('tradingpro_session');
        if (saved) {
            const session = JSON.parse(saved);
            this.isAuthenticated = true;
            this.currentUser = session.user;
            this.isPremium = session.premium;
            this.updateAuthUI();
        }
    },

    setupNavigation() {
        document.querySelectorAll('[data-page]').forEach(link => {
            link.addEventListener('click', (e) => {
                e.preventDefault();
                const page = link.dataset.page;
                this.loadPage(page);
            });
        });
    },

    setupAuth() {
        document.getElementById('loginBtn').addEventListener('click', () => {
            this.loadPage('login');
        });

        document.getElementById('logoutBtn').addEventListener('click', () => {
            this.isAuthenticated = false;
            this.currentUser = null;
            this.isPremium = false;
            localStorage.removeItem('tradingpro_session');
            this.updateAuthUI();
            this.loadPage('dashboard');
        });

        document.getElementById('loginForm').addEventListener('submit', async (e) => {
            e.preventDefault();
            const username = document.getElementById('loginUsername').value;
            const password = document.getElementById('loginPassword').value;

            try {
                const resp = await fetch('/api/auth', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({ username, password })
                });
                const data = await resp.json();
                if (resp.ok) {
                    this.isAuthenticated = true;
                    this.currentUser = data.user;
                    this.isPremium = data.premium;
                    localStorage.setItem('tradingpro_session', JSON.stringify(data));
                    this.updateAuthUI();
                    this.loadPage('dashboard');
                } else {
                    alert('Ошибка: ' + data.error);
                }
            } catch (err) {
                alert('Ошибка соединения с сервером');
            }
        });
    },

    updateAuthUI() {
        const loginBtn = document.getElementById('loginBtn');
        const userInfo = document.getElementById('userInfo');
        const userNameDisplay = document.getElementById('userNameDisplay');

        if (this.isAuthenticated) {
            loginBtn.style.display = 'none';
            userInfo.style.display = 'flex';
            userNameDisplay.textContent = `${this.currentUser} ${this.isPremium ? '👑' : ''}`;
        } else {
            loginBtn.style.display = 'inline-block';
            userInfo.style.display = 'none';
        }
    },

    loadPage(page) {
        // Скрываем все страницы
        document.querySelectorAll('.page').forEach(p => p.style.display = 'none');

        // Показываем нужную
        const target = document.getElementById(`page-${page}`);
        if (target) {
            target.style.display = 'block';
        }

        // Обновляем навигацию
        document.querySelectorAll('[data-page]').forEach(link => {
            link.classList.toggle('active', link.dataset.page === page);
        });

        this.currentPage = page;

        // Загружаем данные для страниц
        if (page === 'dashboard') {
            Dashboard.load();
        } else if (page === 'trading') {
            Trading.load();
        } else if (page === 'languages') {
            Languages.load();
        }
    }
};

// Глобальный объект для доступа
window.App = App;

// Запуск при загрузке
document.addEventListener('DOMContentLoaded', () => App.init());