package core

import "testing"

func TestParseSeries(t *testing.T) {
	page := []byte(`<script>$("#chart-6").msHighcharts({ chartData: [[1779139800000, 76750.90],[1779226200000, 77457.77]], tooltipTitle: 'x' });</script>`)
	s, err := ParseSeries(page, "chart-6")
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Points) != 2 || s.Today != 77457.77 {
		t.Fatalf("unexpected series: %+v", s)
	}
}