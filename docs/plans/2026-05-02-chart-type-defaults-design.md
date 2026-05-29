# Chart Type Defaults & Per-Tracker Selection

**Date:** 2026-05-02

## Problem

`viewCategory()` assigns visuals by tracker type only — no per-tracker config. Count and numeric trackers use the same `renderLineChart` as duration, even when a different chart would communicate the data better (e.g., discrete card counts → bar chart; continuous weight trend → asciigraph line).

## Design

### 1. `ChartType` field on `Tracker`

Add `chart_type string` to `models.Tracker`. Empty string = auto (smart default).

```go
type Tracker struct {
    // ...existing fields...
    ChartType string `json:"chart_type,omitempty"` // "" = auto
}
```

### 2. Chart type constants

In `models/config.go`:

```go
const (
    ChartTypeAuto         = ""
    ChartTypeSparkline    = "sparkline"  // stats text + sparkline bar graph
    ChartTypeBar          = "bar"        // asciigraph bar chart (discrete counts)
    ChartTypeLine         = "line"       // asciigraph continuous line chart
    ChartTypeHeatmap      = "heatmap"    // GitHub-style grid (binary)
    ChartTypeStrip        = "strip"      // compact 7-day row (binary)
    ChartTypeDistribution = "distribution" // star rating + histogram
)
```

### 3. Smart defaults per tracker type

```
binary   → heatmap       (options: heatmap, strip)
duration → sparkline     (options: sparkline, bar, line)
count    → bar           (options: bar, sparkline, line)
numeric  → line          (options: line, sparkline, bar)
rating   → distribution  (options: distribution, sparkline)
text     → (fixed, no choice)
```

### 4. `resolveChartType(t Tracker) string`

Helper: if `t.ChartType` is empty, return `DefaultChartType(t.Type)`.

### 5. New renderer: `renderBarChart`

Uses `asciigraph` with bar-style data for discrete count trackers (e.g., Anki New Cards, Notes Taken). Shows daily values as vertical bars with stats header.

### 6. Update `viewCategory()`

Switch on `resolveChartType(t)` instead of `t.Type`:

```go
switch resolveChartType(t) {
case ChartTypeHeatmap:   // Heatmap(...)
case ChartTypeStrip:     // LastWeekStrip(...)
case ChartTypeSparkline: // renderLineChart(...)
case ChartTypeBar:       // renderBarChart(...)
case ChartTypeLine:      // DualLineChart(...)
case ChartTypeDistribution: // renderRatingCard(...)
}
```

### 7. Setup wizard: chart type picker

In `phaseCustomTrackers`, after the user sets tracker name + type, show a `huh.Select` for chart type with options filtered to the valid choices for that tracker type. Only shown when `mode == "custom"`.

### 8. Apply to user's current config

Set explicit `chart_type` values for:
- `Anki New Cards` (Chinese) → `"bar"`
- `Anki New Cards` (Spanish) → `"bar"`
- `Weight` (Health) → `"line"`
- `Notes Taken` (Reading) → `"bar"`

All others: leave empty (auto picks correct default).

## Out of scope

- Runtime toggle (cycle chart types like hero visuals)
- Per-category chart override
- Review tab chart type changes
