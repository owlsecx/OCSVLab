package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

func qualityReport(d *dataset) *Report {
	r := newReport("Data Quality", d.Source)
	r.Add("Delimiter", d.DelimN)
	r.Add("Columns", strconv.Itoa(len(d.Header)))
	r.AddHL("Rows", strconv.Itoa(len(d.Rows)))
	// ragged rows
	if d.Long > 0 {
		r.AddFinding(Finding{ID: "CSV-RAGGED", Severity: SevMedium, Title: fmt.Sprintf("%d row(s) have more fields than the header", d.Long),
			Subject: d.Source, Description: "Extra fields suggest an unescaped delimiter inside a value; they are kept in columns named extra….", Remediation: "Quote values that contain the delimiter."})
	}
	if d.Short > 0 {
		r.AddFinding(Finding{ID: "CSV-SHORT", Severity: SevMedium, Title: fmt.Sprintf("%d row(s) have fewer fields than the header", d.Short),
			Subject: d.Source, Description: "The missing fields are read as empty.", Remediation: "Write every field, also the empty ones."})
	}
	if bad := strings.Count(strings.Join(d.Header, ""), "\uFFFD"); bad > 0 {
		r.AddFinding(Finding{ID: "CSV-ENCODING", Severity: SevMedium, Title: "The header is no valid UTF-8", Subject: d.Source})
	}
	// duplicate / empty header names
	seen := map[string]int{}
	empties := 0
	for _, h := range d.Header {
		if strings.TrimSpace(h) == "" {
			empties++
		}
		seen[strings.ToLower(strings.TrimSpace(h))]++
	}
	for h, n := range seen {
		if n > 1 && h != "" {
			r.AddFinding(Finding{ID: "CSV-DUPCOL", Severity: SevLow, Title: fmt.Sprintf("Duplicate column name %q (%d×)", h, n), Subject: h})
		}
	}
	if empties > 0 {
		r.AddFinding(Finding{ID: "CSV-EMPTYHDR", Severity: SevLow, Title: fmt.Sprintf("%d empty column header(s)", empties), Subject: d.Source})
	}
	// per-column nulls + type
	var rows [][]string
	for i, h := range d.Header {
		typ := colType(d, i)
		nulls := 0
		mixed := false
		var sawNum, sawStr bool
		for _, row := range d.Rows {
			v := strings.TrimSpace(d.cell(row, i))
			if v == "" {
				nulls++
				continue
			}
			if _, e := strconv.ParseFloat(v, 64); e == nil {
				sawNum = true
			} else {
				sawStr = true
			}
		}
		if sawNum && sawStr && typ == "string" {
			mixed = true
		}
		nr := pct(nulls, len(d.Rows))
		flag := ""
		if nr == 100 {
			flag = color("all null", cRed)
		} else if nr > 50 {
			flag = color("mostly null", cOrange)
		} else if mixed {
			flag = color("mixed types", cYellow)
		}
		rows = append(rows, []string{strconv.Itoa(i + 1), trunc(h, 24), typ, fmt.Sprintf("%.0f%%", nr), flag})
		if nr == 100 {
			r.AddFinding(Finding{ID: "CSV-ALLNULL", Severity: SevLow, Title: "Column is entirely empty: " + h, Subject: h})
		}
	}
	// duplicate rows
	rowSeen := map[string]int{}
	dups := 0
	for _, row := range d.Rows {
		k := strings.Join(row, "\x00")
		rowSeen[k]++
		if rowSeen[k] == 2 {
			dups++
		}
	}
	dupTotal := 0
	for _, n := range rowSeen {
		if n > 1 {
			dupTotal += n - 1
		}
	}
	if dupTotal > 0 {
		r.AddFinding(Finding{ID: "CSV-DUPROW", Severity: SevLow, Title: fmt.Sprintf("%d duplicate row(s) (%d distinct groups)", dupTotal, dups),
			Subject: d.Source, Remediation: "Use Dedupe to remove them."})
	}
	r.SetTable([]string{"#", "Column", "Type", "Null %", "Flag"}, rows)
	if len(r.Findings) == 0 {
		r.AddFinding(Finding{Severity: SevInfo, Title: "No data-quality issues found", Subject: d.Source})
	}
	return r
}

func sortRows(d *dataset, ci int, numeric, desc bool) [][]string {
	out := make([][]string, len(d.Rows))
	copy(out, d.Rows)
	sort.SliceStable(out, func(i, j int) bool {
		a, b := d.cell(out[i], ci), d.cell(out[j], ci)
		less := a < b
		if numeric {
			fa, ea := strconv.ParseFloat(strings.TrimSpace(a), 64)
			fb, eb := strconv.ParseFloat(strings.TrimSpace(b), 64)
			if ea == nil && eb == nil {
				less = fa < fb
			}
		}
		if desc {
			return !less
		}
		return less
	})
	return out
}

func dedupe(rows [][]string) [][]string {
	seen := map[string]bool{}
	var out [][]string
	for _, r := range rows {
		k := strings.Join(r, "\x00")
		if !seen[k] {
			seen[k] = true
			out = append(out, r)
		}
	}
	return out
}
