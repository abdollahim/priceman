package core

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const carBase = "https://www.digikalacars.com"

// Car is one listing from the digikalacars catalog API.
type Car struct {
	Title   string
	Year    string
	Fuel    string
	Gearbox string
	Checks  []string
	Price   float64 // toman, 0 = not listed
	Was     float64 // regular price when discounted, 0 = none
	Promise string
	Link    string
}

type carAPIResponse struct {
	Items []carAPIItem `json:"items"`
}

type carAPIItem struct {
	Subtitle     string  `json:"subtitle"`
	Year         int     `json:"year"`
	FuelType     string  `json:"fuel_type"`
	Transmission string  `json:"transmission"`
	Href         string  `json:"href"`
	PriceMin     float64 `json:"price_min"`
	RegularPrice float64 `json:"regular_price"`
	InStock      bool    `json:"in_stock"`
	Highlights   []struct {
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

	cars := make([]Car, 0, len(api.Items))
	for _, it := range api.Items {
		if !it.InStock {
			continue
		}
		c := Car{
			Title:   it.Subtitle,
			Year:    fmt.Sprint(it.Year),
			Fuel:    it.FuelType,
			Gearbox: it.Transmission,
			Price:   it.PriceMin,
			Link:    carBase + it.Href,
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