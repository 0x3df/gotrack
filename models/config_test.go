package models

import "testing"

func TestDefaultChartType(t *testing.T) {
	cases := []struct {
		typ  TrackerType
		want ChartType
	}{
		{TrackerBinary, ChartTypeHeatmap},
		{TrackerDuration, ChartTypeSparkline},
		{TrackerCount, ChartTypeBar},
		{TrackerNumeric, ChartTypeLine},
		{TrackerRating, ChartTypeDistribution},
		{TrackerText, ChartTypeText},
		{TrackerType("unknown"), ChartTypeSparkline},
	}
	for _, c := range cases {
		got := DefaultChartType(c.typ)
		if got != c.want {
			t.Errorf("DefaultChartType(%q) = %q, want %q", c.typ, got, c.want)
		}
	}
}

func TestResolveChartType_UsesFieldWhenSet(t *testing.T) {
	tr := Tracker{Type: TrackerCount, ChartType: ChartTypeSparkline}
	if got := ResolveChartType(tr); got != ChartTypeSparkline {
		t.Errorf("got %q, want %q", got, ChartTypeSparkline)
	}
}

func TestResolveChartType_FallsBackToDefault(t *testing.T) {
	tr := Tracker{Type: TrackerNumeric}
	if got := ResolveChartType(tr); got != ChartTypeLine {
		t.Errorf("got %q, want %q", got, ChartTypeLine)
	}
}
