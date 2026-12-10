package main

import (
	"math"
	"sort"
	"strconv"
	"strings"
)

func groupBy(d *dataset, groupCol, aggCol int, agg string) (*Report, error) {
	type acc struct {
		count    int
		numN     int
		sum      float64
		min, max float64
		distinct map[string]bool
		hasNum   bool
	}
	groups := map[string]*acc{}
	var order []string
	for _, row := range d.Rows {
		key := d.cell(row, groupCol)
		a := groups[key]
		if a == nil {
			a = &acc{min: math.Inf(1), max: math.Inf(-1), distinct: map[string]bool{}}
			groups[key] = a
			order = append(order, key)
		}
		a.count++
		if aggCol >= 0 {
			v := strings.TrimSpace(d.cell(row, aggCol))
			a.distinct[v] = true
			if f, err := strconv.ParseFloat(v, 64); err == nil {
				a.hasNum = true
				a.numN++
				a.sum += f
				a.min = math.Min(a.min, f)
				a.max = math.Max(a.max, f)
			}
		}
	}
	r := newReport("Group-By", d.Source)
	r.Add("Group column", d.Header[groupCol])
	if aggCol >= 0 {
		r.Add("Aggregate", agg+"("+d.Header[aggCol]+")")
	} else {
		r.Add("Aggregate", "count")
	}
	r.AddHL("Groups", strconv.Itoa(len(groups)))
	sort.SliceStable(order, func(i, j int) bool { return groups[order[i]].count > groups[order[j]].count })
	var rows [][]string
	peak := 0
	for _, k := range order {
		peak = max(peak, groups[k].count)
	}
	for i, k := range order {
		if i >= CFG.MaxHistory || i >= 200 {
			break
		}
		a := groups[k]
		var val string
		switch agg {
		case "count", "":
			val = strconv.Itoa(a.count)
		case "sum":
			val = fmtNum(a.sum)
		case "avg", "mean":
			if a.numN > 0 {
				val = fmtNum(a.sum / float64(a.numN))
			}
		case "min":
			val = fmtNum(a.min)
		case "max":
			val = fmtNum(a.max)
		case "distinct":
			val = strconv.Itoa(len(a.distinct))
		}
		rows = append(rows, []string{trunc(firstNonEmpty(k, "(empty)"), 36), strconv.Itoa(a.count), val, hbar(float64(a.count)/float64(max(peak, 1)), 16, cCyan)})
	}
	label := "Count"
	if aggCol >= 0 {
		label = agg + "(" + d.Header[aggCol] + ")"
	}
	r.SetTable([]string{d.Header[groupCol], "Rows", label, ""}, rows)
	return r, nil
}
