package core

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

const carBase = "https://www.digikalacars.com"

// Car is one listing card from the cars page.
type Car struct {
	Title   string
	Year    string
	Fuel    string
	Gearbox string
	Checks  []string
	Price   float64 // toman, 0 = not listed
	Was     float64 // price before discount, 0 = none
	Promise string
	Link    string
}

// FetchCars downloads the listing page into memory and returns up to limit cards.
func FetchCars(ctx context.Context, client *http.Client, hc HTTPConfig, url string, limit int) ([]Car, error) {
	dbg("cars: GET %s", url)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", hc.UserAgent)
	req.Header.Set("Accept-Language", hc.AcceptLanguage)

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	dbg("cars: status %d", resp.StatusCode)
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("http status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, hc.MaxBodyBytes))
	if err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}
	dbg("cars: received %d bytes into memory", len(body))

	doc, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("parse html: %w", err)
	}
	cars := ParseCars(doc)
	dbg("cars: %d cards found", len(cars))
	if len(cars) == 0 {
		return nil, fmt.Errorf("no car cards found on page")
	}
	if limit > 0 && len(cars) > limit {
		cars = cars[:limit]
	}
	return cars, nil
}

// ParseCars reads every listing card in document order.
func ParseCars(doc *html.Node) []Car {
	var cars []Car
	eachNode(doc, func(n *html.Node) {
		if n.DataAtom == atom.Article && hasClassPrefix(n, "plpCard_plpCard__") {
			c := parseCard(n)
			dbg("cars: card %q year=%q price=%.0f", c.Title, c.Year, c.Price)
			cars = append(cars, c)
		}
	})
	return cars
}

func parseCard(art *html.Node) Car {
	var c Car
	var values []string

	if n := findNode(art, func(n *html.Node) bool { return hasClassPrefix(n, "plpCard_plpCardTitle") }); n != nil {
		c.Title = clean(textOf(n))
	}

	eachNode(art, func(n *html.Node) {
		switch {
		case n.DataAtom == atom.A && hasClassPrefix(n, "plpCard_plpCardHit"):
			if href, ok := attr(n, "href"); ok {
				if strings.HasPrefix(href, "/") {
					href = carBase + href
				}
				c.Link = href
			}
		case hasClassPrefix(n, "plpCard_plpCardSpecValue"):
			values = append(values, clean(textOf(n)))
		case n.DataAtom == atom.Li && hasClassPrefix(n, "plpCard_plpCardCheck__"):
			c.Checks = append(c.Checks, clean(textOf(n)))
		case hasClassPrefix(n, "plpCard_plpCardPriceAmount"):
			c.Price = priceOf(textOf(n))
		case n.DataAtom == atom.S && hasClassPrefix(n, "plpCard_plpCardWas"):
			c.Was = priceOf(textOf(n))
		case hasClassPrefix(n, "plpCard_plpCardPromiseBadge"):
			c.Promise = clean(textOf(n))
		}
	})

	if len(values) > 0 {
		c.Year = values[0]
	}
	if len(values) > 1 {
		c.Fuel = values[1]
	}
	if len(values) > 2 {
		c.Gearbox = values[2]
	}
	return c
}

func priceOf(s string) float64 {
	v, err := normalizeNumber(s)
	if err != nil {
		return 0
	}
	return v
}

// hasClassPrefix matches a class token by prefix, so hashed suffixes can change.
func hasClassPrefix(n *html.Node, prefix string) bool {
	v, ok := attr(n, "class")
	if !ok {
		return false
	}
	for _, f := range strings.Fields(v) {
		if strings.HasPrefix(f, prefix) {
			return true
		}
	}
	return false
}

func eachNode(n *html.Node, fn func(*html.Node)) {
	if n.Type == html.ElementNode {
		fn(n)
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		eachNode(c, fn)
	}
}

// clean converts Persian digits to ASCII and collapses whitespace.
func clean(s string) string {
	s = strings.Map(func(r rune) rune {
		switch {
		case r >= '۰' && r <= '۹':
			return '0' + (r - '۰')
		case r >= '٠' && r <= '٩':
			return '0' + (r - '٠')
		}
		return r
	}, s)
	return strings.Join(strings.Fields(s), " ")
}