package main

import (
	"encoding/csv"
	"encoding/json"
	"strings"
)

func previewTable(header []string, rows [][]string, limit int) ([]string, [][]string) {
	h := make([]string, len(header))
	for i, c := range header {
		h[i] = trunc(c, CFG.MaxWidth)
	}
	var out [][]string
	for i, r := range rows {
		if i >= limit {
			break
		}
		cells := make([]string, len(header))
		for j := range header {
			cells[j] = trunc(strings.ReplaceAll(d_cell(r, j), "\n", " "), CFG.MaxWidth)
		}
		out = append(out, cells)
	}
	return h, out
}

func d_cell(r []string, j int) string {
	if j < len(r) {
		return r[j]
	}
	return ""
}

func writeDelimited(header []string, rows [][]string, comma rune) string {
	var b strings.Builder
	w := csv.NewWriter(&b)
	w.Comma = comma
	w.Write(header)
	w.WriteAll(rows)
	w.Flush()
	return b.String()
}

func toJSON(header []string, rows [][]string) string {
	var objs []map[string]string
	for _, r := range rows {
		o := map[string]string{}
		for j, h := range header {
			o[h] = d_cell(r, j)
		}
		objs = append(objs, o)
	}
	data, _ := json.MarshalIndent(objs, "", "  ")
	return string(data)
}

func toMarkdown(header []string, rows [][]string, limit int) string {
	var b strings.Builder
	esc := func(s string) string { return strings.ReplaceAll(strings.ReplaceAll(s, "|", "\\|"), "\n", " ") }
	b.WriteString("| " + strings.Join(mapS(header, esc), " | ") + " |\n")
	b.WriteString("|" + strings.Repeat("---|", len(header)) + "\n")
	for i, r := range rows {
		if limit > 0 && i >= limit {
			break
		}
		cells := make([]string, len(header))
		for j := range header {
			cells[j] = esc(d_cell(r, j))
		}
		b.WriteString("| " + strings.Join(cells, " | ") + " |\n")
	}
	return b.String()
}

func mapS(in []string, f func(string) string) []string {
	out := make([]string, len(in))
	for i, s := range in {
		out[i] = f(s)
	}
	return out
}
