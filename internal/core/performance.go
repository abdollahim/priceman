package core

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"time"
)

// Point is one daily value from a tgju performance chart.
type Point struct {
	T time.Time
	V float64
}

// Series is one chart's data and the summary numbers derived from it.
type Series struct {
	ChartID string
	Points  []Point
	Average float64
	Today   float64
	DiffPct float64 // today vs average, in percent
}

var pairRe = regexp.MustCompile(`\[\s*(\d+)\s*,\s*([0-9.]+)\s*\]`)

// FetchSeries downloads a performance page into memory and extracts one chart.
func FetchSeries(ctx context.Context, client *http.Client, hc HTTPConfig, url, chartID string) (Series, error) {
	dbg("chart %q: GET %s", chartID, url)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Series{}, err
	}
	req.Header.Set("User-Agent", hc.UserAgent)
	req.Header.Set("Accept-Language", hc.AcceptLanguage)

	resp, err := client.Do(req)
	if err != nil {
		return Series{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Series{}, fmt.Errorf("http status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, hc.MaxBodyBytes))
	if err != nil {
		return Series{}, fmt.Errorf("read body: %w", err)
	}
	dbg("chart %q: received %d bytes into memory", chartID, len(body))
	return ParseSeries(body, chartID)
}

// ParseSeries finds the msHighcharts call for chartID and reads its chartData pairs.
func ParseSeries(page []byte, chartID string) (Series, error) {
	marker := []byte(`$("#` + chartID + `")`)
	i := bytes.Index(page, marker)
	if i < 0 {
		return Series{}, fmt.Errorf("chart %q not found on page", chartID)
	}
	rest := page[i:]
	j := bytes.Index(rest, []byte("chartData:"))
	if j < 0 {
		return Series{}, fmt.Errorf("chart %q: chartData not found", chartID)
	}
	rest = rest[j:]
	// The array ends with "]]"; inner pairs end with "]," so this is the outer close.
	end := bytes.Index(rest, []byte("]]"))
	if end < 0 {
		return Series{}, fmt.Errorf("chart %q: chartData not closed", chartID)
	}
	block := rest[:end+2]

	var pts []Point
	for _, m := range pairRe.FindAllSubmatch(block, -1) {
		ms, err := strconv.ParseInt(string(m[1]), 10, 64)
		if err != nil {
			return Series{}, fmt.Errorf("chart %q: bad timestamp %q", chartID, m[1])
		}
		v, err := strconv.ParseFloat(string(m[2]), 64)
		if err != nil {
			return Series{}, fmt.Errorf("chart %q: bad value %q", chartID, m[2])
		}
		pts = append(pts, Point{T: time.UnixMilli(ms), V: v})
	}
	if len(pts) < 2 {
		return Series{}, fmt.Errorf("chart %q: only %d points", chartID, len(pts))
	}

	s := Series{ChartID: chartID, Points: pts}
	var sum float64
	for _, p := range pts {
		sum += p.V
	}
	s.Average = sum / float64(len(pts))
	s.Today = pts[len(pts)-1].V
	s.DiffPct = (s.Today - s.Average) / s.Average * 100

	dbg("chart %q: %d points, %s to %s, avg=%.2f today=%.2f diff=%+.2f%%",
		chartID, len(pts),
		pts[0].T.Format("2006-01-02"), pts[len(pts)-1].T.Format("2006-01-02"),
		s.Average, s.Today, s.DiffPct)
	return s, nil
}