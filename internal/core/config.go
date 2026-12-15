// internal/core/config.go
package core

import "time"

type ActiveHours struct {
	Enabled  bool   `json:"enabled"`
	Start    string `json:"start"`    // "HH:MM", e.g. "07:00"
	End      string `json:"end"`      // "HH:MM", e.g. "23:00"; the window is [start, end)
	Timezone string `json:"timezone"` // empty = local
}

type Config struct {
	Debug           bool           	`json:"debug"`
	IntervalMinutes int            	`json:"interval_minutes"`
	FetchPacing 	FetchPacing `json:"fetch_pacing"`
	HTTP            HTTPConfig     	`json:"http"`
	Telegram        TelegramConfig 	`json:"telegram"`
	Notifications   NotifyConfig   	`json:"notifications"`
	Log             LogConfig      	`json:"log"`
	SkipDays 		[]string `json:"skip_days"` // e.g. ["friday"]; no messages are sent on these days
	ActiveHours 	ActiveHours `json:"active_hours"`
	Sources         []SourceConfig 	`json:"sources"`
	Charts 			[]ChartConfig 	`json:"charts"`
	ChartSchedule 	ChartSchedule 	`json:"chart_schedule"`
	Cars 			CarConfig 		`json:"cars"`
}

type FetchPacing struct {
	MinGapSeconds int `json:"min_gap_seconds"`
	MaxGapSeconds int `json:"max_gap_seconds"`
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
	Name            string `json:"name"`
	ChatID          string `json:"chat_id"`
	IntervalMinutes int    `json:"interval_minutes"`
	Charts          bool   `json:"charts"`
	Cars            bool   `json:"cars"`
}

// in internal/core/config.go
type TelegramConfig struct {
	Enabled  bool   `json:"enabled"`
	Provider   string      `json:"provider"`
	APIBase    string      `json:"api_base"`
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

type ChartSchedule struct {
	Enabled bool     `json:"enabled"`
	Times   []string `json:"times"`   // local time, "HH:MM"
	Timezone string  `json:"timezone"` // optional, e.g. "Asia/Tehran"; empty = local
}

type ChartConfig struct {
	ID            string `json:"id"`
	Group         string `json:"group"`
	GroupTitle    string `json:"group_title"`
	Title         string `json:"title"`
	URL           string `json:"url"`
	Chart         string `json:"chart"`
	Enabled       bool   `json:"enabled"`
}

type CarConfig struct {
	Enabled  bool     `json:"enabled"`
	URL      string   `json:"url"`
	Limit    int      `json:"limit"`
	Times    []string `json:"times"`
	Timezone string   `json:"timezone"`
}

func (f FetchPacing) Pacing() Pacing {
	return Pacing{
		MinGap: time.Duration(f.MinGapSeconds) * time.Second,
		MaxGap: time.Duration(f.MaxGapSeconds) * time.Second,
	}
}