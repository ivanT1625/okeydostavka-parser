package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
)

type Product struct {
	Name     string `json:"name"`
	Price    string `json:"price"`
	Link     string `json:"link"`
	Category string `json:"category"`
}

type Scraper struct {
	parser *Parser
	config *Config
}

func NewScraper(p *Parser, cfg *Config) *Scraper {
	return &Scraper{parser: p, config: cfg}
}

var categoryURLs = map[string]string{
	"kislomolochnye-produkty": "https://www.okeydostavka.ru/msk/molochnye-produkty-iaitso/molochnye-produkty/kislomolochnye-produkty",
	"konfety":                 "https://www.okeydostavka.ru/msk/sladosti-khleb/konfety",
}

func (s *Scraper) ScrapeCategory(category string) ([]Product, error) {
	url, ok := categoryURLs[category]
	if !ok {
		return nil, fmt.Errorf("unknown category: %s", category)
	}
	log.Printf("📦 Обработка: %s → %s", category, url)

	ctx, cancel := context.WithTimeout(s.parser.ctx, 180*time.Second)
	defer cancel()

	// Навигация
	if err := chromedp.Run(ctx, chromedp.Navigate(url)); err != nil {
		return nil, fmt.Errorf("navigate: %w", err)
	}

	// Ждём body
	if err := chromedp.Run(ctx, chromedp.WaitReady("body", chromedp.ByQuery)); err != nil {
		return nil, fmt.Errorf("wait body: %w", err)
	}

	// 👇 === ВСТАВЬТЕ КОД МАСКИРОВКИ СЮДА === 👇

	// 🎭 Скрываем признаки автоматизации
	_ = chromedp.Run(ctx, chromedp.Evaluate(`
        Object.defineProperty(navigator, 'webdriver', {get: () => undefined});
        Object.defineProperty(navigator, 'plugins', {get: () => [1,2,3]});
        Object.defineProperty(navigator, 'languages', {get: () => ['ru-RU','ru','en-US','en']});
    `, nil))

	// 👆 === КОНЕЦ КОДА МАСКИРОВКИ === 👆

	// 🔥 Долгая пауза для загрузки динамического контента
	log.Println("💤 Ждём загрузку товаров (30 сек)...")
	time.Sleep(30 * time.Second)

	// 🔍 Отладка: сохраняем HTML и считаем карточки
	var pageHTML string
	_ = chromedp.Run(ctx, chromedp.OuterHTML("html", &pageHTML, chromedp.ByQuery))
	_ = os.WriteFile("debug_okey.html", []byte(pageHTML), 0644)

	// 🔍 Проверяем, не вернул ли сайт 403 Forbidden
	if strings.Contains(pageHTML, "Forbidden") || strings.Contains(pageHTML, "access denied") {
		log.Println("❌ Сайт вернул 403 Forbidden — прокси блокируется")
		log.Println("💡 Попробуйте: 1) другой прокси, 2) запуск без прокси для теста")
		return []Product{}, nil // Возвращаем пустой результат, но не ошибку
	}

	var debugInfo map[string]interface{}
	err := chromedp.Run(ctx, chromedp.Evaluate(`() => {
		const cards = document.querySelectorAll('.product[data-role="product-element"]');
		return { count: cards.length, first: cards[0]?.querySelector('.product-name a')?.title || 'N/A' };
	}`, &debugInfo))
	if err != nil {
		log.Printf("⚠️  Ошибка отладки: %v", err)
	} else if debugInfo != nil {
		log.Printf("🔍 Debug: cards=%v, first=%v", debugInfo["count"], debugInfo["first"])
	}

	// Извлечение данных
	jsExtract := `
	(() => {
		const results = [];
		const cards = document.querySelectorAll('.product[data-role="product-element"]');
		for (const card of cards) {
			const link = card.querySelector('.product-name a');
			if (!link) continue;
			const name = link.title?.trim() || link.innerText?.trim();
			const priceEl = card.querySelector('.product-price .label-red, .product-price .offerPrice');
			let price = priceEl?.innerText?.trim() || '';
			if (!price) {
				const m = card.innerText?.match(/(\d[\d\s,]*)\s*[₽р]/);
				if (m) price = m[1].replace(/[\s,]/g, '');
			}
			if (name?.length > 5 && price?.length > 1 && link.href) {
				results.push({ name, price, link: link.href });
			}
		}
		return results.slice(0, 50);
	})();
	`

	var products []Product
	if err := chromedp.Run(ctx, chromedp.Evaluate(jsExtract, &products)); err != nil {
		return nil, fmt.Errorf("extract: %w", err)
	}

	// Нормализация
	for i := range products {
		products[i].Category = category
		products[i].Name = strings.TrimSpace(products[i].Name)
		products[i].Price = cleanPrice(products[i].Price)
		if products[i].Link != "" && !strings.HasPrefix(products[i].Link, "http") {
			products[i].Link = "https://www.okeydostavka.ru" + products[i].Link
		}
	}

	log.Printf("✅ Найдено товаров: %d", len(products))
	return products, nil
}

func cleanPrice(s string) string {
	if s == "" {
		return "0"
	}
	var digits string
	for _, r := range s {
		if r >= '0' && r <= '9' {
			digits += string(r)
		}
	}
	if digits == "" {
		return "0"
	}
	return digits
}
