package main

import "pricewatch/internal/core"

func defaultConfig() core.Config {
	return core.Config{
		IntervalMinutes: 10,
		HTTP: core.HTTPConfig{
			TimeoutSeconds: 40,
			UserAgent:      "Mozilla/5.0 (Linux; Android 14) AppleWebKit/537.36 Chrome/120 Mobile Safari/537.36",
			AcceptLanguage: "fa-IR,fa;q=0.9,en;q=0.8",
			MaxBodyBytes:   10 << 20,
		},
		Sources: []core.SourceConfig{
			{
				Name: "currency", Title: "ارز", URL: "https://www.tgju.org/currency", Kind: "range",
				Items: []core.ItemConfig{
					{ID: "usd", Label: "USD", Icon: "🇺🇸", Slug: "price_dollar_rl", Enabled: true},
					{ID: "eur", Label: "EUR", Icon: "🇪🇺", Slug: "price_eur", Enabled: true},
				},
			},
		},
	}
}