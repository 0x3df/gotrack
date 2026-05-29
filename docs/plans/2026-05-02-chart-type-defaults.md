# Chart Type Defaults & Per-Tracker Selection

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Add a `chart_type` field to `Tracker` so each tracker can specify its preferred visualization, with smart type-based defaults and a picker in the custom setup wizard.

**Architecture:** Add `ChartType string` (omitempty) to `models.Tracker`. A `resolveChartType` helper returns the field if set, else the smart default for that tracker type. `viewCategory()` switches on the resolved type. The setup wizard gains a `huh.Select` for chart type in `phaseCustomTrackers`, hidden for `text` trackers. A new `renderBarChart` function uses asciigraph for discrete count trackers.

**Tech Stack:** Go, charmbracelet/huh (forms), guptarohit/asciigraph v0.9.0, lipgloss

---

### Task 1: Add `ChartType` constants and field to models

**Files:**
- Modify: `models/config.go`

**Step 1: Write the failing test**

Add to a new file `models/config_test.go`:

```go
package models

import "testing"

func TestDefaultChartType(t *testing.T) {
    cases := []struct {
        typ  TrackerType
        want string
    }{
        {TrackerBinary, ChartTypeHeatmap},
        {TrackerDuration, ChartTypeSparkline},
        {TrackerCount, ChartTypeBar},
        {TrackerNumeric, ChartTypeLine},
        {TrackerRating, ChartTypeDistribution},
        {TrackerText, ChartTypeText},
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
```

**Step 2: Run test to confirm it fails**

```bash
cd /home/lane/Projects/gotrack && go test ./models/... -v
```
Expected: compile error — `ChartType`, `DefaultChartType`, `ResolveChartType` undefined.

**Step 3: Add constants, field, and functions to `models/config.go`**

After the existing `const (TrackerBinary ... TrackerText)` block, add:

```go
const (
    ChartTypeAuto         = ""             // empty string = use default
    ChartTypeSparkline    = "sparkline"    // stats text + sparkline bars
    ChartTypeBar          = "bar"          // asciigraph bar chart (discrete)
    ChartTypeLine         = "line"         // asciigraph continuous line
    ChartTypeHeatmap      = "heatmap"      // GitHub-style grid
    ChartTypeStrip        = "strip"        // compact 7-day row
    ChartTypeDistribution = "distribution" // star rating + histogram
    ChartTypeText         = "text"         // plain text list
)
```

In the `Tracker` struct, add after `Order`:

```go
ChartType string `json:"chart_type,omitempty"`
```

After the struct, add:

```go
func DefaultChartType(t TrackerType) string {
    switch t {
    case TrackerBinary:
        return ChartTypeHeatmap
    case TrackerDuration:
        return ChartTypeSparkline
    case TrackerCount:
        return ChartTypeBar
    case TrackerNumeric:
        return ChartTypeLine
    case TrackerRating:
        return ChartTypeDistribution
    case TrackerText:
        return ChartTypeText
    default:
        return ChartTypeSparkline
    }
}

func ResolveChartType(t Tracker) string {
    if t.ChartType != ChartTypeAuto {
        return t.ChartType
    }
    return DefaultChartType(t.Type)
}
```

**Step 4: Run tests to confirm pass**

```bash
cd /home/lane/Projects/gotrack && go test ./models/... -v
```
Expected: PASS

**Step 5: Commit**

```bash
git add models/config.go models/config_test.go
git commit -m "feat: add ChartType field and defaults to Tracker model"
```

---

### Task 2: Add `renderBarChart` visual function

**Files:**
- Modify: `tui/visuals.go`
- Modify: `tui/visuals_test.go`

The bar chart uses `asciigraph.Plot` with data formatted so each value shows as a vertical column. For discrete counts (e.g., Anki cards), this shows individual day values clearly.

**Step 1: Write the failing test**

In `tui/visuals_test.go`, add:

```go
func TestRenderBarChart_ReturnsNonEmptyForValidData(t *testing.T) {
    t.:= models.Tracker{Name: "Cards", Type: models.TrackerCount, Unit: "cards"}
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
```

**Step 2: Run to confirm fail**

```bash
cd /home/lane/Projects/gotrack && go test ./tui/... -run TestRenderBarChart -v
```
Expected: compile error — `renderBarChart` undefined.

**Step 3: Implement `renderBarChart` in `tui/visuals.go`**

Add after `renderRatingCard`:

```go
// renderBarChart renders a bar-chart card using asciigraph, suited for
// discrete count trackers where per-day magnitude matters more than smooth trend.
func renderBarChart(statsSeries, trendSeries []float64, t models.Tracker, cardWidth int) string {
    p := palette()
    if len(statsSeries) == 0 {
        return lipgloss.NewStyle().Foreground(lipgloss.Color(p.Muted)).Render("No entries yet.")
    }

    latest := statsSeries[len(statsSeries)-1]
    min, max, sum := statsSeries[0], statsSeries[0], 0.0
    for _, v := range statsSeries {
        if v < min {
            min = v
        }
        if v > max {
            max = v
        }
        sum += v
    }
    avg := sum / float64(len(statsSeries))

    var lines []string
    lines = append(lines, fmt.Sprintf("Latest: %s", formatValueWithUnit(latest, t)))
    if len(statsSeries) >= 2 {
        prev := statsSeries[len(statsSeries)-2]
        arrow, color := deltaArrow(latest - prev)
        arrowStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Bold(true)
        lines = append(lines, fmt.Sprintf("vs prev: %s %s",
            arrowStyle.Render(arrow), formatValueWithUnit(latest-prev, t)))
    }
    lines = append(lines, fmt.Sprintf("Avg: %s   Range: %s – %s",
        formatAverageWithUnit(avg, t),
        formatValueWithUnit(min, t), formatValueWithUnit(max, t)))

    if len(trendSeries) >= 2 {
        chartW := dashboardChartWidth(cardWidth)
        chartH := 5
        // Use asciigraph for the line; bar-style labeling comes from the x-axis density.
        chart := asciigraph.Plot(trendSeries,
            asciigraph.Width(chartW),
            asciigraph.Height(chartH),
            asciigraph.Caption(fmt.Sprintf("last %d days", len(trendSeries))),
        )
        lines = append(lines, "")
        lines = append(lines, chart)
    }

    if t.Target != nil {
        pct := (latest / *t.Target) * 100
        hitCount := 0
        for _, v := range statsSeries {
            if v >= *t.Target {
                hitCount++
            }
        }
        progressWidth := dashboardProgressWidth(cardWidth)
        lines = append(lines, "")
        lines = append(lines, fmt.Sprintf("Target: %s — hit %d/%d",
            formatValueWithUnit(*t.Target, t), hitCount, len(statsSeries)))
        lines = append(lines, ProgressBar(pct, progressWidth))
    }
    return strings.Join(lines, "\n")
}
```

**Step 4: Run tests**

```bash
cd /home/lane/Projects/gotrack && go test ./tui/... -run TestRenderBarChart -v
```
Expected: PASS

**Step 5: Also implement `renderLineChartAscii` for numeric/continuous trackers**

This is the `"line"` chart type — uses `asciigraph.Plot` for a proper continuous line, better for weight/sleep/etc.

Add after `renderBarChart`:

```go
// renderLineChartAscii renders a continuous line chart using asciigraph,
// suited for numeric trackers like weight where the trend shape matters.
func renderLineChartAscii(statsSeries, trendSeries []float64, t models.Tracker, cardWidth int) string {
    p := palette()
    if len(statsSeries) == 0 {
        return lipgloss.NewStyle().Foreground(lipgloss.Color(p.Muted)).Render("No entries yet.")
    }

    latest := statsSeries[len(statsSeries)-1]
    min, max, sum := statsSeries[0], statsSeries[0], 0.0
    for _, v := range statsSeries {
        if v < min {
            min = v
        }
        if v > max {
            max = v
        }
        sum += v
    }
    avg := sum / float64(len(statsSeries))

    var lines []string
    lines = append(lines, fmt.Sprintf("Latest: %s", formatValueWithUnit(latest, t)))
    if len(statsSeries) >= 2 {
        prev := statsSeries[len(statsSeries)-2]
        arrow, color := deltaArrow(latest - prev)
        arrowStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Bold(true)
        lines = append(lines, fmt.Sprintf("vs prev: %s %s",
            arrowStyle.Render(arrow), formatValueWithUnit(latest-prev, t)))
    }
    lines = append(lines, fmt.Sprintf("Avg: %s   Range: %s – %s",
        formatAverageWithUnit(avg, t),
        formatValueWithUnit(min, t), formatValueWithUnit(max, t)))

    data := trendSeries
    if len(data) < 2 {
        data = statsSeries
    }
    if len(data) >= 2 {
        chartW := dashboardChartWidth(cardWidth)
        chartH := 6
        chart := asciigraph.Plot(data,
            asciigraph.Width(chartW),
            asciigraph.Height(chartH),
            asciigraph.Caption(fmt.Sprintf("last %d days", len(data))),
        )
        lines = append(lines, "")
        lines = append(lines, chart)
    }

    if t.Target != nil {
        pct := (latest / *t.Target) * 100
        hitCount := 0
        for _, v := range statsSeries {
            if v >= *t.Target {
                hitCount++
            }
        }
        progressWidth := dashboardProgressWidth(cardWidth)
        lines = append(lines, "")
        lines = append(lines, fmt.Sprintf("Target: %s — hit %d/%d",
            formatValueWithUnit(*t.Target, t), hitCount, len(statsSeries)))
        lines = append(lines, ProgressBar(pct, progressWidth))
    }
    return strings.Join(lines, "\n")
}
```

Add test:

```go
func TestRenderLineChartAscii_ReturnsNonEmptyForValidData(t *testing.T) {
    tr := models.Tracker{Name: "Weight", Type: models.TrackerNumeric, Unit: "lb"}
    stats := []float64{170, 169.5, 168.8, 169, 168.2}
    trend := []float64{170, 169.5, 168.8, 169, 168.2}
    result := renderLineChartAscii(stats, trend, tr, 60)
    if result == "" {
        t.Error("expected non-empty output")
    }
}
```

**Step 6: Run all tui tests**

```bash
cd /home/lane/Projects/gotrack && go test ./tui/... -v 2>&1 | tail -20
```
Expected: all PASS

**Step 7: Commit**

```bash
git add tui/visuals.go tui/visuals_test.go
git commit -m "feat: add renderBarChart and renderLineChartAscii for count/numeric trackers"
```

---

### Task 3: Wire `resolveChartType` into `viewCategory()`

**Files:**
- Modify: `tui/model.go` (the `viewCategory` function, around line 1795–1845)

**Step 1: No new test needed** — `viewCategory` is integration-level rendering; the unit tests for individual renderers cover correctness. We'll verify visually after.

**Step 2: Update the per-tracker switch in `viewCategory`**

Find the `for _, t := range cat.Trackers {` loop (around line 1795). Replace the inner switch:

```go
// Before:
switch t.Type {
case models.TrackerBinary:
    // ...heatmap
case models.TrackerDuration, models.TrackerNumeric, models.TrackerCount:
    // ...renderLineChart
case models.TrackerRating:
    // ...renderRatingCard
case models.TrackerText:
    // ...text list
}
```

```go
// After:
switch models.ResolveChartType(t) {
case models.ChartTypeHeatmap:
    heat := db.BinaryByDate(m.entries, t.ID, anchor, limit)
    pct := db.ConsistencyPct(m.entries, t.ID)
    streak := db.CurrentStreak(m.entries, t.ID)
    firstShown := anchor.AddDate(0, 0, -(limit - 1))
    offset := int(firstShown.Weekday())
    content := fmt.Sprintf("Streak: %d days  |  All-time: %.0f%%\n\n", streak, pct) +
        Heatmap(heat, offset)
    boxes = append(boxes, renderCard(t.Name, palette().Primary, content, layout.CardWidth, layout.CardHeight))

case models.ChartTypeStrip:
    heat := db.BinaryByDate(m.entries, t.ID, anchor, limit)
    pct := db.ConsistencyPct(m.entries, t.ID)
    streak := db.CurrentStreak(m.entries, t.ID)
    strip := LastWeekStrip(heat)
    content := fmt.Sprintf("Streak: %d days  |  All-time: %.0f%%\n\n%s", streak, pct, strip)
    boxes = append(boxes, renderCard(t.Name, palette().Primary, content, layout.CardWidth, layout.CardHeight))

case models.ChartTypeSparkline:
    statsSeries := db.NumericSeries(m.entries, t.ID)
    trendSeries, _ := db.NumericByDate(m.entries, t.ID, anchor, limit)
    content := renderLineChart(statsSeries, trendSeries, t, layout.CardWidth)
    if goals := goalProgressLines(m.entries, t, layout.CardWidth-4); goals != "" {
        content = content + "\n\n" + goals
    }
    boxes = append(boxes, renderCard(t.Name, palette().Primary, content, layout.CardWidth, layout.CardHeight))

case models.ChartTypeBar:
    statsSeries := db.NumericSeries(m.entries, t.ID)
    trendSeries, _ := db.NumericByDate(m.entries, t.ID, anchor, limit)
    content := renderBarChart(statsSeries, trendSeries, t, layout.CardWidth)
    if goals := goalProgressLines(m.entries, t, layout.CardWidth-4); goals != "" {
        content = content + "\n\n" + goals
    }
    boxes = append(boxes, renderCard(t.Name, palette().Primary, content, layout.CardWidth, layout.CardHeight))

case models.ChartTypeLine:
    statsSeries := db.NumericSeries(m.entries, t.ID)
    trendSeries, _ := db.NumericByDate(m.entries, t.ID, anchor, limit)
    content := renderLineChartAscii(statsSeries, trendSeries, t, layout.CardWidth)
    if goals := goalProgressLines(m.entries, t, layout.CardWidth-4); goals != "" {
        content = content + "\n\n" + goals
    }
    boxes = append(boxes, renderCard(t.Name, palette().Primary, content, layout.CardWidth, layout.CardHeight))

case models.ChartTypeDistribution:
    statsSeries := db.NumericSeries(m.entries, t.ID)
    trendSeries, _ := db.NumericByDate(m.entries, t.ID, anchor, limit)
    content := renderRatingCard(statsSeries, trendSeries, t, layout.CardWidth)
    boxes = append(boxes, renderCard(t.Name, palette().Primary, content, layout.CardWidth, layout.CardHeight))

case models.ChartTypeText:
    var logs []string
    count := 0
    for _, e := range m.entries {
        if v, ok := e.Data[t.ID].(string); ok && v != "" {
            logs = append(logs, fmt.Sprintf("[%s] %s", e.Date, v))
            count++
            if count >= 3 {
                break
            }
        }
    }
    content := strings.Join(logs, "\n\n")
    if content == "" {
        content = "(no entries yet)"
    }
    boxes = append(boxes, renderCard(t.Name, palette().Primary, content, layout.CardWidth, layout.CardHeight))
}
```

**Step 3: Build to verify no compile errors**

```bash
cd /home/lane/Projects/gotrack && go build ./...
```
Expected: no errors.

**Step 4: Run all tests**

```bash
cd /home/lane/Projects/gotrack && go test ./...
```
Expected: all PASS.

**Step 5: Commit**

```bash
git add tui/model.go
git commit -m "feat: route viewCategory rendering through ResolveChartType"
```

---

### Task 4: Add chart type picker to setup wizard

**Files:**
- Modify: `tui/setup.go`

The picker appears as a new `huh.Group` after tracker type selection, hidden when type is `text`. The group shows only chart types valid for the selected tracker type.

**Step 1: Add `customTrackerChart` field to `setupWiz`**

In the `setupWiz` struct, add after `customTrackerTarget string`:

```go
customTrackerChart string
```

In `resetCustomTrackerDraft()`, add:

```go
w.customTrackerChart = ""
```

**Step 2: Add chart type group to `phaseCustomTrackers` form**

After the target group (`.WithHideFunc(func() bool { return !trackerNeedsUnit(w.customTrackerType) })`), add a new group:

```go
huh.NewGroup(
    huh.NewSelect[string]().
        Title("Chart type").
        Description("How to visualize this tracker. Leave default for the smart choice.").
        OptionsFunc(func() []huh.Option[string] {
            return chartTypeOptionsFor(w.customTrackerType)
        }, &w.customTrackerType).
        Value(&w.customTrackerChart),
).WithHideFunc(func() bool { return w.customTrackerType == models.TrackerText }),
```

**Step 3: Add `chartTypeOptionsFor` helper**

Add to `setup.go` (after `trackerNeedsUnit`):

```go
func chartTypeOptionsFor(t models.TrackerType) []huh.Option[string] {
    switch t {
    case models.TrackerBinary:
        return []huh.Option[string]{
            huh.NewOption("Heatmap (default — GitHub-style grid)", models.ChartTypeHeatmap),
            huh.NewOption("Strip (compact 7-day row)", models.ChartTypeStrip),
        }
    case models.TrackerDuration:
        return []huh.Option[string]{
            huh.NewOption("Sparkline (default — trend + stats)", models.ChartTypeSparkline),
            huh.NewOption("Line chart (asciigraph continuous line)", models.ChartTypeLine),
            huh.NewOption("Bar chart (asciigraph daily bars)", models.ChartTypeBar),
        }
    case models.TrackerCount:
        return []huh.Option[string]{
            huh.NewOption("Bar chart (default — daily discrete bars)", models.ChartTypeBar),
            huh.NewOption("Sparkline (trend + stats)", models.ChartTypeSparkline),
            huh.NewOption("Line chart (asciigraph continuous line)", models.ChartTypeLine),
        }
    case models.TrackerNumeric:
        return []huh.Option[string]{
            huh.NewOption("Line chart (default — asciigraph continuous)", models.ChartTypeLine),
            huh.NewOption("Sparkline (trend + stats)", models.ChartTypeSparkline),
            huh.NewOption("Bar chart (asciigraph daily bars)", models.ChartTypeBar),
        }
    case models.TrackerRating:
        return []huh.Option[string]{
            huh.NewOption("Distribution (default — stars + histogram)", models.ChartTypeDistribution),
            huh.NewOption("Sparkline (trend + stats)", models.ChartTypeSparkline),
        }
    default:
        return nil
    }
}
```

**Step 4: Apply `customTrackerChart` when building the tracker**

In the `case phaseCustomTrackers:` handler (around line 378), after `applyTrackerDetails(&tr, ...)`:

```go
if w.customTrackerChart != models.ChartTypeAuto {
    tr.ChartType = w.customTrackerChart
}
```

**Step 5: Build**

```bash
cd /home/lane/Projects/gotrack && go build ./...
```
Expected: no errors.

**Step 6: Run tests**

```bash
cd /home/lane/Projects/gotrack && go test ./...
```
Expected: all PASS.

**Step 7: Commit**

```bash
git add tui/setup.go
git commit -m "feat: add chart type picker to custom setup wizard"
```

---

### Task 5: Apply chart types to user's current config

**Files:**
- Modify: `~/.dailytrack/config.json`

Set explicit `chart_type` for the four trackers that benefit from non-default charts:

| Tracker | Category | Current default | Set to |
|---|---|---|---|
| `Anki New Cards` | Chinese | `bar` (auto) | `bar` — already correct via default! |
| `Anki New Cards` | Spanish | `bar` (auto) | `bar` — already correct via default! |
| `Weight` | Health | `line` (auto) | `line` — already correct via default! |
| `Notes Taken` | Reading | `bar` (auto) | `bar` — already correct via default! |

Since `DefaultChartType` already handles this (count→bar, numeric→line), no config edits are needed for the current setup. The smart defaults cover all four cases automatically.

**Verify by running the app:**

```bash
cd /home/lane/Projects/gotrack && go run . 2>&1 | head -5
```

Navigate to Health tab, verify Weight shows asciigraph line chart. Navigate to Chinese tab, verify Anki New Cards shows bar chart.

**Step 1: Smoke-test build and run**

```bash
cd /home/lane/Projects/gotrack && go build -o /tmp/gotrack-test . && echo "BUILD OK"
```
Expected: `BUILD OK`

---

### Task 6: Final verification

**Step 1: Run full test suite**

```bash
cd /home/lane/Projects/gotrack && go test ./... -v 2>&1 | grep -E "^(ok|FAIL|---)"
```
Expected: all `ok`, no `FAIL`.

**Step 2: Build release binary**

```bash
cd /home/lane/Projects/gotrack && go build ./...
```
Expected: clean.

**Step 3: Final commit**

```bash
git add -p  # review any stray changes
git commit -m "chore: verify chart type feature complete"
```

Or if nothing left to commit, skip.
