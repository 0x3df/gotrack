package tui

import (
	"strings"
	"testing"

	"dailytrack/models"
)

func TestTrendDeltaStrip_IncludesTrendDirection(t *testing.T) {
	got := TrendDeltaStrip(12, 10)
	if !strings.Contains(got, "Recent: 12.00") {
		t.Fatalf("TrendDeltaStrip() missing recent value: %q", got)
	}
	if !strings.Contains(got, "Prev: 10.00") {
		t.Fatalf("TrendDeltaStrip() missing prev value: %q", got)
	}
	if !strings.Contains(got, "↑") {
		t.Fatalf("TrendDeltaStrip() missing upward indicator: %q", got)
	}
}

func TestTargetHitMeter_FormatsRateAndBar(t *testing.T) {
	got := TargetHitMeter(3, 4, 20)
	if !strings.Contains(got, "3/4 hits (75%)") {
		t.Fatalf("TargetHitMeter() missing summary: %q", got)
	}
	if !strings.Contains(got, "%") || !strings.Contains(got, "[") {
		t.Fatalf("TargetHitMeter() missing bar output: %q", got)
	}
}

func TestWeekdayConsistencyBars_OutputsSevenLines(t *testing.T) {
	weekday := [7]float64{10, 20, 30, 40, 50, 60, 70}
	got := WeekdayConsistencyBars(weekday)
	lines := strings.Split(got, "\n")
	if len(lines) != 7 {
		t.Fatalf("WeekdayConsistencyBars() lines = %d, want 7", len(lines))
	}
	if !strings.HasPrefix(lines[0], "Su ") {
		t.Fatalf("first line prefix = %q, want Sunday day prefix", lines[0])
	}
}

func TestDualLineChart_RendersWithTwoSeries(t *testing.T) {
	primary := []float64{1, 2, 3, 4}
	secondary := []float64{4, 3, 2, 1}
	got := DualLineChart(primary, secondary, 20, 4)
	if strings.TrimSpace(got) == "" {
		t.Fatal("DualLineChart() returned empty output")
	}
}

func TestCorrelationReadout_IncludesRAndSampleSize(t *testing.T) {
	got := CorrelationReadout(0.82, 18, "Deep Work", "Mood")
	if !strings.Contains(got, "+0.82") {
		t.Fatalf("missing r value: %q", got)
	}
	if !strings.Contains(got, "n=18") {
		t.Fatalf("missing sample size: %q", got)
	}
	if !strings.Contains(got, "strong") {
		t.Fatalf("missing strength label: %q", got)
	}
}

func TestLastWeekStrip_HandlesShorterHistory(t *testing.T) {
	got := LastWeekStrip([]bool{true, false, true})
	if strings.TrimSpace(got) == "" {
		t.Fatal("empty output for short history")
	}
}

func TestLeaderboardBars_RendersRankedRows(t *testing.T) {
	rows := []LeaderboardRow{
		{Label: "Weight", Delta: -1.4},
		{Label: "Sleep", Delta: 0.8},
	}
	got := LeaderboardBars(rows, 10)
	if !strings.Contains(got, "Weight") || !strings.Contains(got, "Sleep") {
		t.Fatalf("LeaderboardBars() missing labels: %q", got)
	}
	if !strings.Contains(got, "↓") || !strings.Contains(got, "↑") {
		t.Fatalf("LeaderboardBars() missing trend signs: %q", got)
	}
}

func TestRenderBarChart_ReturnsNonEmptyForValidData(t *testing.T) {
	tr := models.Tracker{Name: "Cards", Type: models.TrackerCount, Unit: "cards"}
	stats := []float64{10, 15, 8, 20, 5}
	trend := []float64{10, 15, 8, 20, 5}
	result := renderBarChart(stats, trend, tr, 60)
	if result == "" {
		t.Error("expected non-empty output")
	}
	if !strings.Contains(result, "Latest") {
		t.Errorf("expected 'Latest' header, got: %s", result)
	}
}

func TestRenderBarChart_EmptyDataReturnsNoData(t *testing.T) {
	tr := models.Tracker{Name: "Cards", Type: models.TrackerCount}
	result := renderBarChart(nil, nil, tr, 60)
	if result == "" {
		t.Error("expected non-empty fallback")
	}
}

func TestRenderLineChartAscii_ReturnsNonEmptyForValidData(t *testing.T) {
	tr := models.Tracker{Name: "Weight", Type: models.TrackerNumeric, Unit: "lb"}
	stats := []float64{170, 169.5, 168.8, 169, 168.2}
	trend := []float64{170, 169.5, 168.8, 169, 168.2}
	result := renderLineChartAscii(stats, trend, tr, 60)
	if result == "" {
		t.Error("expected non-empty output")
	}
	if !strings.Contains(result, "Latest") {
		t.Errorf("expected 'Latest' header, got: %s", result)
	}
}

func TestRenderLineChartAscii_EmptyDataReturnsNoData(t *testing.T) {
	tr := models.Tracker{Name: "Weight", Type: models.TrackerNumeric}
	result := renderLineChartAscii(nil, nil, tr, 60)
	if result == "" {
		t.Error("expected non-empty fallback")
	}
}

func TestRenderLineChartAscii_FallsBackToStatsSeries(t *testing.T) {
	tr := models.Tracker{Name: "Weight", Type: models.TrackerNumeric, Unit: "lb"}
	stats := []float64{170, 169.5, 168.8, 169, 168.2}
	// nil trendSeries — function should fall back to statsSeries for the chart
	result := renderLineChartAscii(stats, nil, tr, 60)
	if !strings.Contains(result, "Latest") {
		t.Error("expected stats header")
	}
	// With 5 statsSeries points, a chart should appear (data >= 2)
	if !strings.Contains(result, "last 5 days") {
		t.Errorf("expected fallback chart caption 'last 5 days', got:\n%s", result)
	}
}
