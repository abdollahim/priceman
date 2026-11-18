// internal/core/config.go
package core

type Config struct {
	Debug           bool           `json:"debug"`
	IntervalMinutes int            `json:"interval_minutes"`
	HTTP            HTTPConfig     `json:"http"`
	Telegram        TelegramConfig `json:"telegram"`
	Notifications   NotifyConfig   `json:"notifications"`
	Log             LogConfig      `json:"log"`
	Sources         []SourceConfig `json:"sources"`
}

type LogConfig struct {
	Enabled bool   `json:"enabled"`
	Path    string `json:"path"`
}

type HTTPConfig struct {
	TimeoutSeconds int    `json:"timeout_seconds"`
	UserAgent      string `json:"user_agent"`
	AcceptLanguage string `json:"accept_language"`
	MaxBodyBytes   int64  `json:"max_body_bytes"`
}

type Recipient struct {
	ChatID          string `json:"chat_id"`
	IntervalMinutes int    `json:"interval_minutes"`
}

// in internal/core/config.go
type TelegramConfig struct {
	Enabled  bool   `json:"enabled"`
	Recipients []Recipient `json:"recipients"`
	TokenEnv string `json:"token_env"`
	Token    string `json:"token"`
}

type NotifyConfig struct {
	DesktopOnChange bool `json:"desktop_on_change"`
}

type SourceConfig struct {
	Name  string       `json:"name"`
	Title string       `json:"title"`
	URL   string       `json:"url"`
	Kind  string       `json:"kind"`
	Items []ItemConfig `json:"items"`
}

type ItemConfig struct {
	ID      string `json:"id"`
	Label   string `json:"label"`
	Icon    string `json:"icon"`
	Slug    string `json:"slug"`
	Enabled bool   `json:"enabled"`
}