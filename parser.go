package main

import (
	"context"
	"log"

	"github.com/chromedp/chromedp"
)

type Parser struct {
	ctx    context.Context
	cancel context.CancelFunc
}

func NewParser(cfg *Config) (*Parser, error) {
	ctx, baseCancel := context.WithCancel(context.Background())

	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.UserAgent("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/120.0.0.0 Safari/537.36"),
		chromedp.WindowSize(1920, 1080),

		// 🛡️ Скрываем признаки автоматизации
		chromedp.Flag("disable-blink-features", "AutomationControlled"),
		chromedp.Flag("disable-features", "IsolateOrigins,site-per-process"),

		// 🌐 Реалистичные настройки
		chromedp.Flag("lang", "ru-RU,ru"),
		chromedp.Flag("accept-lang", "ru-RU,ru,en-US,en"),
	)

	if cfg.ProxyURL != "" {
		log.Printf("🔌 Прокси: %s", cfg.ProxyURL)
		opts = append(opts, chromedp.ProxyServer(cfg.ProxyURL))
	}
	if cfg.Headless {
		opts = append(opts, chromedp.Headless)
	}

	allocCtx, allocCancel := chromedp.NewExecAllocator(ctx, opts...)
	taskCtx, taskCancel := chromedp.NewContext(allocCtx)

	cancel := func() {
		taskCancel()
		allocCancel()
		baseCancel()
	}

	return &Parser{ctx: taskCtx, cancel: cancel}, nil
}

func (p *Parser) Close() {
	if p.cancel != nil {
		p.cancel()
	}
}
