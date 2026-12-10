package main

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

func columnStats(d *dataset, ci int) *Report {
	name := d.Header[ci]
	typ := colType(d, ci)
	r := newReport("Column Stats: "+name, d.Source)
	r.Add("Column", name)
	r.Add("Type", typ)
	var nums []float64
	freq := map[string]int{}
	nulls, total := 0, len(d.Rows)
	for _, row := range d.Rows {
		v := strings.TrimSpace(d.cell(row, ci))
		if v == "" {
			nulls++
			continue
		}
		freq[v]++
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			nums = append(nums, f)
		}
	}
	r.Add("Rows", strconv.Itoa(total))
	r.Add("Nulls", fmt.Sprintf("%d (%.1f%%)", nulls, pct(nulls, total)))
	r.AddHL("Distinct values", strconv.Itoa(len(freq)))
	if isNumericType(typ) && len(nums) > 0 {
		st := computeStats(nums)
		sorted := append([]float64(nil), nums...)
		sort.Float64s(sorted)
		sum := 0.0
		for _, x := range nums {
			sum += x
		}
		r.AddHL("Sum", fmtNum(sum))
		r.AddHL("Mean", fmtNum(st.Mean))
		r.Add("Min / Max", fmtNum(st.Min)+" / "+fmtNum(st.Max))
		r.Add("Median (p50)", fmtNum(st.P50))
		r.Add("p25 / p75", fmtNum(percentile(sorted, 25))+" / "+fmtNum(percentile(sorted, 75)))
		r.Add("Std deviation", fmtNum(st.Stdev))
		// histogram
		r.SetTable([]string{"Bucket", "Count", ""}, histogram(nums, st.Min, st.Max))
	} else {
		type kv struct {
			k string
			v int
		}
		var ks []kv
		for k, v := range freq {
			ks = append(ks, kv{k, v})
		}
		sort.SliceStable(ks, func(i, j int) bool { return ks[i].v > ks[j].v })
		peak := 1
		if len(ks) > 0 {
			peak = ks[0].v
		}
		var rows [][]string
		for i, e := range ks {
			if i >= 20 {
				break
			}
			rows = append(rows, []string{trunc(e.k, 40), strconv.Itoa(e.v), fmt.Sprintf("%.1f%%", pct(e.v, total)), hbar(float64(e.v)/float64(peak), 18, cCyan)})
		}
		r.SetTable([]string{"Value", "Count", "Share", ""}, rows)
		if len(ks) > 20 {
			r.Note(fmt.Sprintf("Showing the top 20 of %d distinct values.", len(ks)))
		}
	}
	return r
}

func histogram(nums []float64, mn, mx float64) [][]string {
	const nb = 10
	if mx <= mn {
		return [][]string{{fmtNum(mn), strconv.Itoa(len(nums)), hbar(1, 20, cCyan)}}
	}
	counts := make([]int, nb)
	w := (mx - mn) / nb
	for _, v := range nums {
		i := int((v - mn) / w)
		counts[min(i, nb-1)]++
	}
	peak := 0
	for _, c := range counts {
		peak = max(peak, c)
	}
	var rows [][]string
	for i, c := range counts {
		lo, hi := mn+float64(i)*w, mn+float64(i+1)*w
		rows = append(rows, []string{fmtNum(lo) + "–" + fmtNum(hi), strconv.Itoa(c), hbar(float64(c)/float64(max(peak, 1)), 22, cMagenta)})
	}
	return rows
}

func fmtNum(f float64) string {
	if f == math.Trunc(f) && math.Abs(f) < 1e15 {
		return groupDigits(int64(f))
	}
	// round to 4 decimals and trim trailing zeros for a clean display
	s := strconv.FormatFloat(f, 'f', 4, 64)
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	return s
}

func pct(n, d int) float64 {
	if d == 0 {
		return 0
	}
	return float64(n) / float64(d) * 100
}
