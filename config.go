package main

import (
	"flag"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	ProxyURL   string
	Headless   bool
	SiteURL    string
	Categories []string
	OutputFile string
	TimeoutSec int
	DelayMs    int
}

func LoadConfig() *Config {
	// Переменные окружения + флаги (флаги приоритетнее)
	cfg := &Config{
		ProxyURL:   getEnv("PROXY_URL", ""),
		Headless:   getBoolEnv("HEADLESS", true),
		SiteURL:    getEnv("SITE_URL", "https://www.okeydostavka.ru"),
		OutputFile: getEnv("OUTPUT_FILE", "output.json"),
		TimeoutSec: getIntEnv("TIMEOUT_SEC", 60),
		DelayMs:    getIntEnv("DELAY_MS", 1000),
	}

	// Флаги командной строки
	flag.StringVar(&cfg.ProxyURL, "proxy", cfg.ProxyURL,
		"Proxy URL: http://host:port или socks5://host:port (3proxy: http://127.0.0.1:3128)")
	flag.StringVar(&cfg.SiteURL, "site", cfg.SiteURL, "Базовый URL сайта")
	flag.StringVar(&cfg.OutputFile, "out", cfg.OutputFile, "Файл вывода")
	flag.BoolVar(&cfg.Headless, "headless", cfg.Headless, "Режим без интерфейса")
	flag.IntVar(&cfg.TimeoutSec, "timeout", cfg.TimeoutSec, "Таймаут в секундах")

	flag.IntVar(&cfg.DelayMs, "delay", cfg.DelayMs, "Задержка между запросами (мс)")

	categories := flag.String("cats", "milk,bread", "Категории через запятую")
	flag.Parse()

	if *categories != "" {
		cfg.Categories = parseCategories(*categories)
	}

	// Валидация прокси если указан
	if cfg.ProxyURL != "" {
		if err := validateProxyURL(cfg.ProxyURL); err != nil {
			fmt.Fprintf(os.Stderr, "⚠️  Предупреждение: неверный формат прокси: %v\n", err)
			fmt.Fprintln(os.Stderr, "   Примеры: http://127.0.0.1:3128, socks5://127.0.0.1:1080")
		}
	}

	return cfg
}

// ✅ Валидация формата proxy URL
func validateProxyURL(proxy string) error {
	if proxy == "" {
		return nil
	}

	// Добавляем схему если нет
	if !strings.Contains(proxy, "://") {
		proxy = "http://" + proxy
	}

	u, err := url.Parse(proxy)
	if err != nil {
		return fmt.Errorf("parse error: %w", err)
	}

	if u.Host == "" {
		return fmt.Errorf("отсутствует host:port")
	}

	// Поддерживаемые схемы
	validSchemes := map[string]bool{
		"http": true, "https": true,
		"socks5": true, "socks5h": true, "socks4a": true,
	}
	if !validSchemes[u.Scheme] {
		return fmt.Errorf("неподдерживаемая схема: %s", u.Scheme)
	}

	return nil
}

// === Хелперы ===

func getEnv(key, defaultValue string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultValue
}

func getIntEnv(key string, defaultValue int) int {
	if val := os.Getenv(key); val != "" {
		if i, err := strconv.Atoi(val); err == nil {
			return i
		}
	}
	return defaultValue
}

func getBoolEnv(key string, defaultValue bool) bool {
	if val := os.Getenv(key); val != "" {
		if b, err := strconv.ParseBool(val); err == nil {
			return b
		}
	}
	return defaultValue
}

func parseCategories(s string) []string {
	// Простой парсер: "milk,bread" -> ["milk", "bread"]
	var result []string
	for _, cat := range splitByComma(s) {
		if cat != "" {
			result = append(result, cat)
		}
	}
	return result
}

func splitByComma(s string) []string {
	var result []string
	var current string
	for _, r := range s {
		if r == ',' {
			result = append(result, current)
			current = ""
		} else {
			current += string(r)
		}
	}
	if current != "" {
		result = append(result, current)
	}
	return result
}
