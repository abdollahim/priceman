package core

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
)

const carBase = "https://www.digikalacars.com"

// Car is one listing from the digikalacars catalog API.
type Car struct {
	Title       string
	Year        string
	Fuel        string
	Gearbox     string
	Condition   string // خودرو نو
	Checks      []string
	Price       float64
	Was         float64
	Delivery    string // تحویل ۵ روزه, filled once the field name is known
	Link        string
	Stock       int
	BodyType    string
	Seating     string
	Colors      []string
	DiscountEnd string
}

type carAPIResponse struct {
	Items []carAPIItem `json:"items"`
}

type carAPIItem struct {
	Subtitle       string  `json:"subtitle"`
	Year           int     `json:"year"`
	FuelType       string  `json:"fuel_type"`
	Transmission   string  `json:"transmission"`
	Href           string  `json:"href"`
	PriceMin       float64 `json:"price_min"`
	RegularPrice   float64 `json:"regular_price"`
	InStock        bool    `json:"in_stock"`
	Available      int     `json:"available"`
	BodyType       string  `json:"body_type"`
	Seating        string  `json:"seating"`
	DiscountEndsAt string  `json:"discount_ends_at"`
	Colors         []struct {
		Name string `json:"name"`
	} `json:"colors"`
	Highlights []struct {
		Label string `json:"label"`
	} `json:"highlights"`
}

// FetchCars calls the catalog API and returns up to limit in-stock cars.
// url is the full API URL from config, including sort, page and per_page.
func FetchCars(ctx context.Context, client *http.Client, hc HTTPConfig, url string, limit int) ([]Car, error) {
	dbg("cars: GET %s", url)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", hc.UserAgent)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Accept-Language", hc.AcceptLanguage)
	req.Header.Set("Referer", carBase+"/")
	req.Header.Set("Origin", carBase)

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
	dbg("cars: received %d bytes", len(body))

	var api carAPIResponse
	if err := json.Unmarshal(body, &api); err != nil {
		return nil, fmt.Errorf("decode json: %w", err)
	}

	var raw struct {
		Items []map[string]any `json:"items"`
	}
	if json.Unmarshal(body, &raw) == nil && len(raw.Items) > 0 {
		keys := make([]string, 0, len(raw.Items[0]))
		for k := range raw.Items[0] {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		dbg("cars: item keys: %s", strings.Join(keys, ","))
	}

	cars := make([]Car, 0, len(api.Items))
	for _, it := range api.Items {
		if !it.InStock {
			continue
		}
		c := Car{
			Title:       it.Subtitle,
			Year:        fmt.Sprint(it.Year),
			Fuel:        it.FuelType,
			Gearbox:     it.Transmission,
			Condition:   "خودرو نو",
			Price:       it.PriceMin,
			Link:        carBase + it.Href,
			Stock:       it.Available,
			BodyType:    it.BodyType,
			Seating:     it.Seating,
			DiscountEnd: it.DiscountEndsAt,
		}
		for _, col := range it.Colors {
			c.Colors = append(c.Colors, col.Name)
		}
		if it.RegularPrice > it.PriceMin {
			c.Was = it.RegularPrice
		}
		for _, h := range it.Highlights {
			c.Checks = append(c.Checks, h.Label)
		}
		dbg("cars: %q year=%s price=%.0f", c.Title, c.Year, c.Price)
		cars = append(cars, c)
	}

	dbg("cars: %d in stock", len(cars))
	if len(cars) == 0 {
		return nil, fmt.Errorf("no cars in response")
	}
	if limit > 0 && len(cars) > limit {
		cars = cars[:limit]
	}
	return cars, nil
}