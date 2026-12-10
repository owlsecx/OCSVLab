package main

import (
	"context"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
)

var current *dataset

func needData() bool {
	if current == nil {
		warnMsg("Load a CSV first (option 1).")
		return false
	}
	return true
}

func schemaReport(d *dataset) *Report {
	r := newReport("CSV Schema", d.Source)
	r.Add("Delimiter", d.DelimN)
	r.AddHL("Columns", strconv.Itoa(len(d.Header)))
	r.AddHL("Rows", strconv.Itoa(len(d.Rows)))
	var rows [][]string
	for i, h := range d.Header {
		rows = append(rows, []string{strconv.Itoa(i + 1), h, colType(d, i), trunc(sampleVal(d, i), 30)})
	}
	r.SetTable([]string{"#", "Column", "Type", "Example"}, rows)
	return r
}

func sampleVal(d *dataset, ci int) string {
	for _, r := range d.Rows {
		if v := strings.TrimSpace(d.cell(r, ci)); v != "" {
			return v
		}
	}
	return ""
}

func moduleLoad(ctx context.Context) {
	printHeader("Load CSV / TSV")
	section("Input")
	p := askFile("CSV/TSV path")
	ds, err := loadDataset(p)
	if !handleErr(err) {
		return
	}
	current = ds
	okMsg(fmt.Sprintf("Loaded %s — %d columns, %d rows (%s-delimited)", filepath.Base(p), len(ds.Header), len(ds.Rows), ds.DelimN))
	finishReport(schemaReport(ds))
}

func moduleColumnPick(prompt string) int {
	section(prompt)
	for i, h := range current.Header {
		fmt.Printf("  %s %s %s\n", color(fmt.Sprintf("[%d]", i+1), cGreen), padRight(h, 24), color(colType(current, i), cDim))
	}
	fmt.Println()
	for {
		c := ask("Column name or number")
		if ci := current.colIndex(c); ci >= 0 {
			return ci
		}
		errMsg("Unknown column.")
	}
}

func modulePreview(ctx context.Context) {
	printHeader("Preview Rows")
	if !needData() {
		return
	}
	n := askInt("How many rows", CFG.Preview, 1, 10000)
	h, rows := previewTable(current.Header, current.Rows, n)
	r := newReport("Preview", current.Source)
	r.Add("Showing", fmt.Sprintf("%d of %d rows", min(n, len(current.Rows)), len(current.Rows)))
	r.SetTable(h, rows)
	finishReport(r)
}

func moduleSelect(ctx context.Context) {
	printHeader("Select / Project Columns")
	if !needData() {
		return
	}
	section("Columns")
	for i, h := range current.Header {
		fmt.Printf("  %s %s\n", color(fmt.Sprintf("[%d]", i+1), cGreen), h)
	}
	fmt.Println()
	spec := askRequired("Columns to keep (names or numbers, comma separated)")
	var idx []int
	var hdr []string
	for _, c := range strings.Split(spec, ",") {
		ci := current.colIndex(strings.TrimSpace(c))
		if ci < 0 {
			errMsg("Unknown column: " + c)
			return
		}
		idx = append(idx, ci)
		hdr = append(hdr, current.Header[ci])
	}
	var rows [][]string
	for _, row := range current.Rows {
		nr := make([]string, len(idx))
		for k, ci := range idx {
			nr[k] = current.cell(row, ci)
		}
		rows = append(rows, nr)
	}
	r := newReport("Select", current.Source)
	r.AddHL("Columns kept", strconv.Itoa(len(idx)))
	ph, pr := previewTable(hdr, rows, CFG.Preview)
	r.SetTable(ph, pr)
	r.Body = ""
	finishSubset(r, hdr, rows, "selected")
}

func moduleFilter(ctx context.Context) {
	printHeader("Filter Rows")
	if !needData() {
		return
	}
	hintMsg("Condition: column op value. Ops: == != ~ (contains) > < >= <=. Join with AND / OR.")
	hintMsg(`Example:  age > 30 AND country == US      status ~ error`)
	section("Input")
	expr := askRequired("Filter expression")
	preds, join, err := parseFilter(current, expr)
	if !handleErr(err) {
		return
	}
	rows := current.filter(preds, join)
	r := newReport("Filter", current.Source)
	r.Add("Expression", expr)
	r.AddHL("Matched rows", fmt.Sprintf("%d of %d", len(rows), len(current.Rows)))
	ph, pr := previewTable(current.Header, rows, CFG.Preview)
	r.SetTable(ph, pr)
	finishSubset(r, current.Header, rows, "filtered")
}

func moduleSort(ctx context.Context) {
	printHeader("Sort Rows")
	if !needData() {
		return
	}
	ci := moduleColumnPick("Sort by column")
	numeric := isNumericType(colType(current, ci))
	desc := askYN("Descending order?", false)
	rows := sortRows(current, ci, numeric, desc)
	r := newReport("Sort", current.Source)
	r.AddHL("Sorted by", current.Header[ci])
	r.Add("Order", map[bool]string{true: "descending", false: "ascending"}[desc])
	ph, pr := previewTable(current.Header, rows, CFG.Preview)
	r.SetTable(ph, pr)
	finishSubset(r, current.Header, rows, "sorted")
}

func moduleDedupe(ctx context.Context) {
	printHeader("De-duplicate Rows")
	if !needData() {
		return
	}
	rows := dedupe(current.Rows)
	r := newReport("Dedupe", current.Source)
	r.AddHL("Rows", fmt.Sprintf("%d → %d (removed %d)", len(current.Rows), len(rows), len(current.Rows)-len(rows)))
	ph, pr := previewTable(current.Header, rows, CFG.Preview)
	r.SetTable(ph, pr)
	finishSubset(r, current.Header, rows, "deduped")
}

func moduleStats(ctx context.Context) {
	printHeader("Column Statistics")
	if !needData() {
		return
	}
	ci := moduleColumnPick("Column to analyse")
	finishReport(columnStats(current, ci))
}

func moduleGroup(ctx context.Context) {
	printHeader("Group-By Aggregate")
	if !needData() {
		return
	}
	gc := moduleColumnPick("Group by column")
	agg := "count"
	aggCol := -1
	if askYN("Aggregate a numeric column (no = just count)?", true) {
		aggCol = moduleColumnPick("Column to aggregate")
		agg = menuChoiceVal("Aggregate function", []string{"sum", "avg", "min", "max", "distinct", "count"})
	}
	r, err := groupBy(current, gc, aggCol, agg)
	if handleErr(err) {
		finishReport(r)
	}
}

func menuChoiceVal(prompt string, opts []string) string {
	var pairs [][2]string
	for i, o := range opts {
		pairs = append(pairs, [2]string{strconv.Itoa(i + 1), o})
	}
	ch := menuChoice(pairs, prompt)
	i, _ := strconv.Atoi(ch)
	return opts[i-1]
}

func moduleQuality(ctx context.Context) {
	printHeader("Data Quality Report")
	if !needData() {
		return
	}
	finishReport(qualityReport(current))
}

func moduleConvert(ctx context.Context) {
	printHeader("Convert / Export")
	if !needData() {
		return
	}
	section("Format")
	f := menuChoiceVal("Convert to", []string{"json", "markdown", "csv", "tsv"})
	var content, ext string
	switch f {
	case "json":
		content, ext = toJSON(current.Header, current.Rows), ".json"
	case "markdown":
		content, ext = toMarkdown(current.Header, current.Rows, 0), ".md"
	case "tsv":
		content, ext = writeDelimited(current.Header, current.Rows, '\t'), ".tsv"
	default:
		content, ext = writeDelimited(current.Header, current.Rows, ','), ".csv"
	}
	base := strings.TrimSuffix(filepath.Base(current.Source), filepath.Ext(current.Source))
	r := newReport("Convert → "+f, current.Source)
	r.AddHL("Output size", groupDigits(int64(len(content)))+" bytes")
	r.Body = trunc(content, 2000)
	r.Copy = content
	r.Print()
	r.SkipPrint = true
	saveToLocation([]byte(content), base+ext)
	logResult(r.Test, current.Source, f)
}

// finishSubset prints a subset result and offers to save it as CSV or make it current.
func finishSubset(r *Report, header []string, rows [][]string, verb string) {
	logResult(r.Test, current.Source, fmt.Sprintf("%d rows %s", len(rows), verb))
	r.Print()
	r.SkipPrint = true
	fmt.Println()
	if askYN("Make this the current dataset (chain more operations)?", false) {
		current = &dataset{Header: header, Rows: rows, Delim: current.Delim, DelimN: current.DelimN, Source: current.Source + " [" + verb + "]"}
		okMsg("Current dataset is now the " + verb + " result.")
	}
	if askYN("Save to a CSV file?", false) {
		saveToLocation([]byte(writeDelimited(header, rows, ',')), verb+".csv")
	}
	offerClipboard(writeDelimited(header, rows, ','))
}

var menuItems []menuItem

func init() {
	menuItems = []menuItem{
		{"1", cGreen, "Load CSV", "Open a file, detect delimiter + types", moduleLoad},
		{"2", cGreen, "Preview", "Show the first rows", modulePreview},
		{"3", cGreen, "Select Columns", "Project a subset of columns", moduleSelect},
		{"4", cCyan, "Filter Rows", "col op value, AND/OR", moduleFilter},
		{"5", cCyan, "Sort", "Order by a column", moduleSort},
		{"6", cCyan, "Dedupe", "Remove duplicate rows", moduleDedupe},
		{"7", cMagenta, "Column Stats", "Numeric + categorical statistics", moduleStats},
		{"8", cMagenta, "Group-By", "Aggregate: count/sum/avg/min/max", moduleGroup},
		{"9", cMagenta, "Data Quality", "Nulls, dupes, mixed types, ragged", moduleQuality},
		{"C", cOrange, "Convert / Export", "JSON, Markdown, CSV, TSV", moduleConvert},
		{"S", cYellow, "Settings", "Delimiter, preview, header, width", moduleSettings},
		{"H", cYellow, "History", "View & search past operations", showHistory},
		{"?", cBlue, "Help", "Usage guide", showHelp},
		{"X", cRed, "Exit", "", nil},
	}
}

func toolHelp(h helpBox) {
	h.Hdr("WORKFLOW")
	h.Rows("1. Load a CSV/TSV (delimiter and column types are detected).",
		"2. Filter / select / sort / dedupe — each can become the current dataset.",
		"3. Stats, group-by and a data-quality report.",
		"4. Export to JSON, Markdown, CSV or TSV.")
	h.End()
	h.Hdr("FILTER SYNTAX")
	h.Rows("column op value   ·   ops: == != ~ (contains) > < >= <=",
		"join with AND or OR:   age > 30 AND status ~ active",
		"columns by name or 1-based number")
	h.End()
	h.Hdr("CLI USAGE  (scripting)")
	h.Rows("OCSVLab --help",
		"OCSVLab --file data.csv --schema",
		"OCSVLab --file data.csv --filter 'age > 30 AND country == US' --out f.csv",
		"OCSVLab --file data.csv --select name,age --format json",
		"OCSVLab --file data.csv --stats salary",
		"OCSVLab --file data.csv --group department --agg avg --on salary",
		"OCSVLab --file data.csv --quality --json       OCSVLab --file data.csv --sort age --desc")
	h.End()
}
