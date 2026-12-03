package main

import "pricewatch/internal/core"

// defaultConfig holds the sources shown on the phone. Values mirror config.json.
// The phone only fetches and displays; it never sends messages and holds no token.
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
					{ID: "usd", Label: "دلار آمریکا - USD", Icon: "🇺🇸", Slug: "price_dollar_rl", Enabled: true},
					{ID: "cad", Label: "دلار کانادا - CAD", Icon: "🇨🇦", Slug: "price_cad", Enabled: true},
					{ID: "aud", Label: "دلار استرالیا - AUD", Icon: "🇦🇺", Slug: "price_aud", Enabled: true},
					{ID: "eur", Label: "یورو اروپا - EUR", Icon: "🇪🇺", Slug: "price_eur", Enabled: true},
					{ID: "gbp", Label: "پوند انگلیس - GBP", Icon: "🇬🇧", Slug: "price_gbp", Enabled: true},
					{ID: "aed", Label: "درهم امارات - AED", Icon: "🇦🇪", Slug: "price_aed", Enabled: true},
					{ID: "try", Label: "لیر ترکیه - TRY", Icon: "🇹🇷", Slug: "price_try", Enabled: true},
				},
			},
			{
				Name: "gold", Title: "طلا و نقره", URL: "https://www.tgju.org/gold-chart", Kind: "range",
				Items: []core.ItemConfig{
					{ID: "gold18", Label: "طلای عیار ۱۸ - GOLD", Icon: "🥇", Slug: "geram18", Enabled: true},
					{ID: "gold24", Label: "طلای ۲۴ عیار", Icon: "🥇", Slug: "geram24", Enabled: false},
					{ID: "gold740", Label: "طلای ۷۴۰", Icon: "🥇", Slug: "gold_740k", Enabled: false},
					{ID: "gold_used", Label: "طلای دست دوم", Icon: "🥇", Slug: "gold_mini_size", Enabled: false},
					{ID: "silver999", Label: "نقره عیار ۹۹۹ - SILVER", Icon: "🥈", Slug: "silver_999", Enabled: true},
					{ID: "silver925", Label: "نقره ۹۲۵", Icon: "🥈", Slug: "silver_925", Enabled: false},
				},
			},
			{
				Name: "coin", Title: "سکه", URL: "https://www.tgju.org/coin", Kind: "range",
				Items: []core.ItemConfig{
					{ID: "emami", Label: "سکه امامی - EMAMI", Icon: "🟡", Slug: "sekee", Enabled: true},
					{ID: "bahar", Label: "سکه بهار آزادی - BAHAR", Icon: "🟡", Slug: "sekeb", Enabled: true},
					{ID: "nim", Label: "نیم سکه - NIM", Icon: "🟡", Slug: "nim", Enabled: true},
					{ID: "rob", Label: "ربع سکه - ROB", Icon: "🟡", Slug: "rob", Enabled: true},
					{ID: "gerami", Label: "سکه گرمی - GERAMI", Icon: "🟡", Slug: "gerami", Enabled: true},
				},
			},
			{
				Name: "crypto", Title: "ارز دیجیتال", URL: "https://www.tgju.org/crypto", Kind: "crypto",
				Items: []core.ItemConfig{
					{ID: "btc", Label: "BTC", Icon: "₿", Slug: "crypto-bitcoin", Enabled: true},
					{ID: "eth", Label: "ETH", Icon: "Ξ", Slug: "crypto-ethereum", Enabled: true},
					{ID: "usdt", Label: "USDT", Icon: "💵", Slug: "crypto-tether", Enabled: true},
					{ID: "bnb", Label: "BNB", Icon: "🔶", Slug: "crypto-bnb", Enabled: true},
					{ID: "xrp", Label: "XRP", Icon: "✕", Slug: "crypto-xrp", Enabled: true},
					{ID: "sol", Label: "SOL", Icon: "◎", Slug: "crypto-solana", Enabled: true},
					{ID: "usdc", Label: "USDC", Icon: "💲", Slug: "crypto-usd-coin", Enabled: true},
					{ID: "trx", Label: "TRX", Icon: "🔺", Slug: "crypto-tron", Enabled: true},
					{ID: "doge", Label: "DOGE", Icon: "🐕", Slug: "crypto-dogecoin", Enabled: true},
					{ID: "zec", Label: "ZEC", Icon: "ⓩ", Slug: "crypto-zcash", Enabled: true},
					{ID: "xmr", Label: "XMR", Icon: "ɱ", Slug: "crypto-monero", Enabled: true},
				},
			},
		},
	}
}