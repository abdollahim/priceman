// internal/core/collect.go
package core

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

type Item struct {
	ID, Group, Label, Icon, Kind string
	Live, Low, High       float64
	USD, Rial             float64
	Time                  string
	FetchedAt             time.Time
	Err                   error
}

func LoadConfig(path string) (Config, error) {
	var c Config
	data, err := os.ReadFile(path)
	if err != nil {
		return c, fmt.Errorf("read config: %w", err)
	}
	if err := json.Unmarshal(data, &c); err != nil {
		return c, fmt.Errorf("parse config: %w", err)
	}
	SetDebug(c.Debug)
	dbg("config loaded from %s: %d sources, interval=%dm", path, len(c.Sources), c.IntervalMinutes)
	return c, nil
}

// Collect runs the full pipeline: fetch each source into memory, parse the
// enabled items, and return raw values. Errors are kept per item.
func Collect(ctx context.Context, cfg Config) []Item {
	client := &http.Client{Timeout: time.Duration(cfg.HTTP.TimeoutSeconds) * time.Second}
	now := time.Now()
	var out []Item

	for _, src := range cfg.Sources {
		enabled := enabledItems(src)
		dbg("source %q: %d enabled of %d items", src.Name, len(enabled), len(src.Items))
		if len(enabled) == 0 {
			continue
		}

		doc, err := fetchDoc(ctx, client, cfg.HTTP, src)
		if err != nil {
			dbg("source %q: fetch failed: %v", src.Name, err)
			for _, ic := range enabled {
				out = append(out, Item{ID: ic.ID, Group: src.Name, Label: ic.Label, Icon: ic.Icon, Kind: src.Kind, FetchedAt: now, Err: err})
			}
			continue
		}

		for _, ic := range enabled {
			it := Item{ID: ic.ID, Group: src.Name, Label: ic.Label, Icon: ic.Icon, Kind: src.Kind, FetchedAt: now}
			dbg("item %q: searching row data-market-nameslug=%q", ic.ID, ic.Slug)
			it.Err = parseItem(doc, ic.Slug, src.Kind, &it)
			if it.Err != nil {
				dbg("item %q: FAILED: %v", ic.ID, it.Err)
			} else {
				dbg("item %q: OK -> %s", ic.ID, describe(it, src.Kind))
			}
			out = append(out, it)
		}
	}
	return out
}

func enabledItems(src SourceConfig) []ItemConfig {
	var list []ItemConfig
	for _, ic := range src.Items {
		if ic.Enabled {
			list = append(list, ic)
		}
	}
	return list
}

func fetchOnce(ctx context.Context, client *http.Client, hc HTTPConfig, src SourceConfig) (*html.Node, error) {
	dbg("source %q: GET %s", src.Name, src.URL)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, src.URL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", hc.UserAgent)
	req.Header.Set("Accept-Language", hc.AcceptLanguage)

	start := time.Now()
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	dbg("source %q: status %d in %v, content-type=%q", src.Name, resp.StatusCode, time.Since(start), resp.Header.Get("Content-Type"))
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("http status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, hc.MaxBodyBytes))
	if err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}
	dbg("source %q: received %d bytes into memory", src.Name, len(body))

	doc, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("parse html: %w", err)
	}
	rows := countNodes(doc, func(n *html.Node) bool {
		_, ok := attr(n, "data-market-nameslug")
		return n.DataAtom == atom.Tr && ok
	})
	dbg("source %q: html parsed, %d table rows with data-market-nameslug", src.Name, rows)
	return doc, nil
}

// fetchDoc retries transient 5xx responses (gateway errors) a few times,
// and logs each attempt so retries are visible in the log.
func fetchDoc(ctx context.Context, client *http.Client, hc HTTPConfig, src SourceConfig) (*html.Node, error) {
	const maxAttempts = 3
	var (
		doc *html.Node
		err error
	)
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		doc, err = fetchOnce(ctx, client, hc, src)
		if err == nil {
			return doc, nil
		}
		if !isRetryable(err) || attempt == maxAttempts {
			break
		}
		dbg("source %q: attempt %d/%d failed (%v), retrying in 5s", src.Name, attempt, maxAttempts, err)
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(5 * time.Second):
		}
	}
	return nil, err
}

// isRetryable reports whether an error is transient: a 5xx response,
// a timeout, or a dropped connection. Client errors (4xx) are not retried.
func isRetryable(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	if strings.HasPrefix(msg, "http status 5") {
		return true
	}
	var ne net.Error
	if errors.As(err, &ne) {
		return true
	}
	return strings.Contains(msg, "connection reset") || strings.Contains(msg, "EOF")
}

func parseItem(doc *html.Node, slug, kind string, it *Item) error {
	tr := findNode(doc, func(n *html.Node) bool {
		v, ok := attr(n, "data-market-nameslug")
		return ok && n.DataAtom == atom.Tr && v == slug
	})
	if tr == nil {
		return fmt.Errorf("row %q not found on page", slug)
	}
	dbg("item %q: row found", it.ID)

	switch kind {
	case "range":
		cells := directCells(tr)
		dbg("item %q: row has %d cells", it.ID, len(cells))
		if len(cells) < 5 {
			return fmt.Errorf("row %q: expected 5+ cells, got %d", slug, len(cells))
		}
		var err error
		if it.Live, err = parseCell(it.ID, "live", cells[0]); err != nil {
			return err
		}
		if it.Low, err = parseCell(it.ID, "low", cells[2]); err != nil {
			return err
		}
		if it.High, err = parseCell(it.ID, "high", cells[3]); err != nil {
			return err
		}
		it.Time = textOf(cells[4])

	case "crypto":
		usdNode := findNode(tr, func(n *html.Node) bool {
			v, ok := attr(n, "data-market-name")
			return ok && v == "p"
		})
		rialNode := findNode(tr, func(n *html.Node) bool {
			_, ok := attr(n, "data-market-p")
			return ok
		})
		if usdNode == nil || rialNode == nil {
			return fmt.Errorf("row %q: price nodes missing (usd=%v rial=%v)", slug, usdNode != nil, rialNode != nil)
		}
		var err error
		if it.USD, err = parseCell(it.ID, "usd", usdNode); err != nil {
			return err
		}
		if it.Rial, err = parseCell(it.ID, "rial", rialNode); err != nil {
			return err
		}

	default:
		return fmt.Errorf("unknown kind %q", kind)
	}
	return nil
}

func parseCell(id, field string, n *html.Node) (float64, error) {
	raw := textOf(n)
	v, err := normalizeNumber(raw)
	if err != nil {
		return 0, fmt.Errorf("%s: cannot parse %q: %w", field, raw, err)
	}
	dbg("item %q: %s raw=%q -> %v", id, field, raw, v)
	return v, nil
}

func describe(it Item, kind string) string {
	if kind == "crypto" {
		return fmt.Sprintf("usd=%v rial=%v", it.USD, it.Rial)
	}
	return fmt.Sprintf("live=%v low=%v high=%v time=%s", it.Live, it.Low, it.High, it.Time)
}

// normalizeNumber converts Persian/Arabic digits to ASCII and drops separators.
func normalizeNumber(s string) (float64, error) {
	var b strings.Builder
	for _, r := range strings.TrimSpace(s) {
		switch {
		case r >= '۰' && r <= '۹':
			b.WriteRune('0' + (r - '۰'))
		case r >= '٠' && r <= '٩':
			b.WriteRune('0' + (r - '٠'))
		case r == '٫' || r == '.':
			b.WriteRune('.')
		case r == ',' || r == '٬' || r == ' ' || r == '\u200c':
		default:
			b.WriteRune(r)
		}
	}
	return strconv.ParseFloat(b.String(), 64)
}

func findNode(n *html.Node, match func(*html.Node) bool) *html.Node {
	if n.Type == html.ElementNode && match(n) {
		return n
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if f := findNode(c, match); f != nil {
			return f
		}
	}
	return nil
}

func countNodes(n *html.Node, match func(*html.Node) bool) int {
	count := 0
	if n.Type == html.ElementNode && match(n) {
		count++
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		count += countNodes(c, match)
	}
	return count
}

func attr(n *html.Node, key string) (string, bool) {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val, true
		}
	}
	return "", false
}

func textOf(n *html.Node) string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(x *html.Node) {
		if x.Type == html.TextNode {
			b.WriteString(x.Data)
		}
		for c := x.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return strings.TrimSpace(b.String())
}

func directCells(tr *html.Node) []*html.Node {
	var cells []*html.Node
	for c := tr.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && c.DataAtom == atom.Td {
			cells = append(cells, c)
		}
	}
	return cells
}