package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

// ===================== ДАННЫЕ =====================

type User struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Premium  bool   `json:"premium"`
}

type TradingSignal struct {
	Pair   string  `json:"pair"`
	Action string  `json:"action"` // BUY / SELL
	Entry  float64 `json:"entry"`
	Target float64 `json:"target"`
	Stop   float64 `json:"stop"`
	Reason string  `json:"reason"`
}

type Lesson struct {
	Title   string `json:"title"`
	Content string `json:"content"`
	Level   string `json:"level"` // beginner / intermediate / advanced
}

type LangLesson struct {
	Title    string `json:"title"`
	Language string `json:"language"`
	Text     string `json:"text"`
	Translation string `json:"translation"`
}

type Presentation struct {
	Title  string   `json:"title"`
	Slides []string `json:"slides"`
}

// ===================== ХРАНИЛИЩЕ =====================

var users = map[string]User{
	"demo":  {Username: "demo", Password: "demo123", Premium: false},
	"pro":   {Username: "pro", Password: "pro123", Premium: true},
}

var tradingSignals = []TradingSignal{
	{Pair: "BTC/USDT", Action: "BUY", Entry: 67450, Target: 71200, Stop: 65100, Reason: "Bullish breakout above resistance, high volume"},
	{Pair: "ETH/USDT", Action: "BUY", Entry: 3420, Target: 3680, Stop: 3280, Reason: "Momentum shift, MACD bullish crossover"},
	{Pair: "SOL/USDT", Action: "SELL", Entry: 142.5, Target: 128.0, Stop: 150.0, Reason: "Bearish divergence on RSI, rejection at resistance"},
}

var tradingLessons = []Lesson{
	{Title: "Основы технического анализа", Content: "Свечные паттерны: молот, поглощение, доджи. Уровни поддержки и сопротивления. Трендовые линии.", Level: "beginner"},
	{Title: "Управление рисками", Content: "Правило 1-2% на сделку. Risk/Reward ratio. Диверсификация портфеля.", Level: "beginner"},
	{Title: "Индикаторы: RSI, MACD, Bollinger Bands", Content: "RSI: зоны перекупленности/перепроданности. MACD: сигнальные линии. Bollinger: сжатие и расширение.", Level: "intermediate"},
	{Title: "Снайпинг входов: Volume Profile", Content: "POC, VAH, VAL. Определение зон накопления и распределения.", Level: "advanced"},
	{Title: "Психология трейдинга", Content: "FOMO, реваншизм, дисциплина. Дневник трейдера. Чеклист перед входом.", Level: "intermediate"},
	{Title: "Фундаментальный анализ криптовалют", Content: "TVL, FDV, токеномика. Чтение whitepaper. Оценка команды.", Level: "advanced"},
}

var langLessons = []LangLesson{
	{Title: "Приветствия", Language: "english", Text: "Hello, how are you?", Translation: "Привет, как дела?"},
	{Title: "Основные фразы", Language: "english", Text: "I want to learn trading.", Translation: "Я хочу изучать трейдинг."},
	{Title: "Приветствия", Language: "korean", Text: "안녕하세요, 잘 지내세요?", Translation: "Здравствуйте, как поживаете?"},
	{Title: "Базовый корейский", Language: "korean", Text: "저는 트레이딩을 배우고 싶어요.", Translation: "Я хочу изучать трейдинг."},
	{Title: "Приветствия", Language: "arabic", Text: "السلام عليكم، كيف حالك؟", Translation: "Мир вам, как дела?"},
	{Title: "Базовый арабский", Language: "arabic", Text: "أريد أن أتعلم التداول.", Translation: "Я хочу изучать трейдинг."},
}

// ===================== MIDDLEWARE =====================

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func jsonResponse(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func errorResponse(w http.ResponseWriter, msg string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

// ===================== ХЕНДЛЕРЫ =====================

func authHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		errorResponse(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var creds struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&creds); err != nil {
		errorResponse(w, "Invalid request", http.StatusBadRequest)
		return
	}
	user, exists := users[creds.Username]
	if !exists || user.Password != creds.Password {
		errorResponse(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}
	jsonResponse(w, map[string]interface{}{
		"token":   fmt.Sprintf("tok_%s_%d", user.Username, time.Now().Unix()),
		"user":    user.Username,
		"premium": user.Premium,
	})
}

func signalsHandler(w http.ResponseWriter, r *http.Request) {
	jsonResponse(w, tradingSignals)
}

func lessonsHandler(w http.ResponseWriter, r *http.Request) {
	level := r.URL.Query().Get("level")
	if level == "" {
		jsonResponse(w, tradingLessons)
		return
	}
	var filtered []Lesson
	for _, l := range tradingLessons {
		if l.Level == level {
			filtered = append(filtered, l)
		}
	}
	jsonResponse(w, filtered)
}

func langLessonsHandler(w http.ResponseWriter, r *http.Request) {
	lang := r.URL.Query().Get("lang")
	if lang == "" {
		jsonResponse(w, langLessons)
		return
	}
	var filtered []LangLesson
	for _, l := range langLessons {
		if strings.ToLower(l.Language) == strings.ToLower(lang) {
			filtered = append(filtered, l)
		}
	}
	jsonResponse(w, filtered)
}

func codegenHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		errorResponse(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Prompt string `json:"prompt"`
		Lang   string `json:"lang"` // python, javascript, go, bash, etc
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		errorResponse(w, "Invalid request", http.StatusBadRequest)
		return
	}

	// Генерация кода на основе запроса (упрощённая логика)
	code := generateCode(req.Prompt, req.Lang)
	jsonResponse(w, map[string]string{
		"code":  code,
		"lang":  req.Lang,
		"notes": "Это базовый шаблон. Для продвинутой генерации нужно подключить AI API.",
	})
}

func generateCode(prompt, lang string) string {
	promptLower := strings.ToLower(prompt)

	switch lang {
	case "python":
		if strings.Contains(promptLower, "rsi") || strings.Contains(promptLower, "индикатор") {
			return `import pandas as pd
import numpy as np

def calculate_rsi(prices, period=14):
    delta = prices.diff()
    gain = (delta.where(delta > 0, 0)).rolling(window=period).mean()
    loss = (-delta.where(delta < 0, 0)).rolling(window=period).mean()
    rs = gain / loss
    rsi = 100 - (100 / (1 + rs))
    return rsi

# Пример использования
data = pd.DataFrame({'close': [100, 102, 101, 105, 107, 106, 110, 108, 109, 111, 115, 113, 114, 118, 120]})
data['RSI'] = calculate_rsi(data['close'])
print(data)`
		}
		if strings.Contains(promptLower, "moving average") || strings.Contains(promptLower, "скользящая") {
			return `def sma(data, period):
    return data.rolling(window=period).mean()

def ema(data, period):
    return data.ewm(span=period, adjust=False).mean()`
		}
		return `# Код по вашему запросу: ` + prompt + `
# Сгенерировано TradingPro Academy
def solution():
    """Реализация: ` + prompt + `"""
    pass`
	case "javascript":
		if strings.Contains(promptLower, "fetch") || strings.Contains(promptLower, "api") {
			return `async function fetchSignals() {
    try {
        const response = await fetch('/api/signals');
        const data = await response.json();
        return data;
    } catch (error) {
        console.error('Ошибка:', error);
    }
}`
		}
		return `// Код по вашему запросу: ${prompt}
function solution() {
    // Ваша реализация
    console.log("TradingPro Academy");
}`
	case "go":
		return `package main

import "fmt"

func main() {
    fmt.Println("TradingPro Academy - Go Code Generator")
    // Код по запросу: ` + prompt + `
}`
	case "bash":
		return `#!/bin/bash
# TradingPro Academy - скрипт по запросу: ${prompt}
echo "Выполняю: ${prompt}"`
	default:
		return `// Код на ${lang} по запросу: ${prompt}
// Поддержка языков: python, javascript, go, bash`
	}
}

func presentationHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		errorResponse(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Topic string `json:"topic"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		errorResponse(w, "Invalid request", http.StatusBadRequest)
		return
	}

	p := generatePresentation(req.Topic)
	jsonResponse(w, p)
}

func generatePresentation(topic string) Presentation {
	title := "Презентация: " + topic
	slides := []string{
		"# " + title,
		"## Введение\n\nЧто такое " + topic + "? Основные концепции и определения.",
		"## Ключевые аспекты\n\n- Аспект 1: Анализ\n- Аспект 2: Стратегия\n- Аспект 3: Риск-менеджмент",
		"## Практические примеры\n\nПример 1: Базовая реализация\nПример 2: Продвинутые техники",
		"## Заключение\n\nОсновные выводы и рекомендации.\n\nСпасибо за внимание!",
	}
	return Presentation{Title: title, Slides: slides}
}

func dailyPlanHandler(w http.ResponseWriter, r *http.Request) {
	plan := map[string]interface{}{
		"date":   time.Now().Format("2006-01-02"),
		"plan":   "План действий на сегодня (сгенерирован AI)",
		"tasks": []map[string]string{
			{"time": "09:00", "task": "Открыть графики BTC, ETH; проверить зоны ликвидности"},
			{"time": "09:30", "task": "Выставить лимитные ордера по сигналам"},
			{"time": "11:00", "task": "Изучить урок: Управление рисками"},
			{"time": "13:00", "task": "Практика языка: английский (15 мин)"},
			{"time": "14:00", "task": "Анализ рынка: поиск паттернов на 4H таймфрейме"},
			{"time": "16:00", "task": "Создать презентацию по стратегии дня"},
			{"time": "18:00", "task": "Подведение итогов, запись в дневник трейдера"},
		},
		"tip": "Сегодня Биткоин тестирует уровень $67,500. Следи за объёмами!",
	}
	jsonResponse(w, plan)
}

func translateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		errorResponse(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Text string `json:"text"`
		From string `json:"from"`
		To   string `json:"to"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		errorResponse(w, "Invalid request", http.StatusBadRequest)
		return
	}

	// Имитация перевода (в реальности нужно подключить API)
	translated := fmt.Sprintf("[Перевод: %s -> %s] %s", req.From, req.To, req.Text)
	jsonResponse(w, map[string]string{
		"original":    req.Text,
		"translated":  translated,
		"from":        req.From,
		"to":          req.To,
		"note":        "Это симуляция. Подключите DeepL/Google Translate API для реального перевода.",
	})
}

// ===================== СТАТИКА И ЗАПУСК =====================

func main() {
	mux := http.NewServeMux()

	// API
	mux.HandleFunc("/api/auth", authHandler)
	mux.HandleFunc("/api/signals", signalsHandler)
	mux.HandleFunc("/api/lessons", lessonsHandler)
	mux.HandleFunc("/api/lang-lessons", langLessonsHandler)
	mux.HandleFunc("/api/codegen", codegenHandler)
	mux.HandleFunc("/api/presentation", presentationHandler)
	mux.HandleFunc("/api/daily-plan", dailyPlanHandler)
	mux.HandleFunc("/api/translate", translateHandler)

	// Статика
	fs := http.FileServer(http.Dir("./static"))
	mux.Handle("/", fs)

	handler := corsMiddleware(mux)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("🚀 TradingPro Academy запущен на http://localhost:%s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, handler))
}