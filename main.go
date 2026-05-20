package main

import (
	"log"
	"strings"
)

func main() {
	// 1. Загрузка конфигурации
	cfg := LoadConfig()
	log.Printf("🚀 Запуск парсера: site=%s, proxy=%s", cfg.SiteURL, cfg.ProxyURL)

	if cfg.ProxyURL == "" {
		log.Println("⚠️  Предупреждение: PROXY_URL не задан. Некоторые сайты могут блокировать запросы.")
	}

	// 2. Инициализация парсера
	parser, err := NewParser(cfg)
	if err != nil {
		log.Fatalf("❌ Ошибка инициализации парсера: %v", err)
	}
	defer parser.Close()

	// 3. Инициализация скрейпера
	scraper := NewScraper(parser, cfg)

	// 4. Сбор данных по категориям
	var allProducts []Product
	for _, category := range cfg.Categories {
		products, err := scraper.ScrapeCategory(category)
		if err != nil {
			log.Printf("⚠️  Ошибка в категории %s: %v", category, err)
			continue
		}
		allProducts = append(allProducts, products...)
	}

	// 5. Сохранение результатов
	if len(allProducts) == 0 {
		log.Println("⚠️  Не найдено ни одного товара")
		return
	}

	// JSON
	jsonFile := cfg.OutputFile
	if !strings.HasSuffix(jsonFile, ".json") {
		jsonFile += ".json"
	}
	if err := SaveToJSON(allProducts, jsonFile); err != nil {
		log.Fatalf("❌ Ошибка сохранения JSON: %v", err)
	}
	log.Printf("💾 Сохранено в %s (%d товаров)", jsonFile, len(allProducts))

	// CSV (опционально)
	csvFile := strings.TrimSuffix(cfg.OutputFile, ".json") + ".csv"
	if err := SaveToCSV(allProducts, csvFile); err != nil {
		log.Printf("⚠️  Не удалось сохранить CSV: %v", err)
	} else {
		log.Printf("💾 Сохранено в %s", csvFile)
	}

	// Вывод превью
	log.Println("📋 Примеры товаров:")
	for i, p := range allProducts {
		if i >= 3 {
			break
		}
		log.Printf("   • %s — %s ₽", p.Name, p.Price)
	}
}
