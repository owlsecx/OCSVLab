package main

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

type dataset struct {
	Long, Short int // rows with more or fewer fields than the header
	Header      []string
	Rows        [][]string
	Delim       rune
	DelimN      string
	Source      string
}

func detectDelim(sample string) (rune, string) {
	lines := strings.Split(sample, "\n")
	best, bestName, bestScore := ',', "comma", -1.0
	for _, d := range []struct {
		r    rune
		name string
	}{{',', "comma"}, {'\t', "tab"}, {';', "semicolon"}, {'|', "pipe"}} {
		counts := []int{}
		for _, l := range lines {
			if strings.TrimSpace(l) == "" {
				continue
			}
			counts = append(counts, strings.Count(l, string(d.r)))
			if len(counts) >= 20 {
				break
			}
		}
		if len(counts) == 0 || counts[0] == 0 {
			continue
		}
		// score: high field count, low variance
		mean := 0.0
		for _, c := range counts {
			mean += float64(c)
		}
		mean /= float64(len(counts))
		varr := 0.0
		for _, c := range counts {
			varr += (float64(c) - mean) * (float64(c) - mean)
		}
		varr /= float64(len(counts))
		score := mean - varr
		if score > bestScore {
			best, bestName, bestScore = d.r, d.name, score
		}
	}
	return best, bestName
}

func loadDataset(path string) (*dataset, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, errors.New("file is empty")
	}
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	head := data
	if len(head) > 65536 {
		head = head[:65536]
	}
	if bytes.IndexByte(head, 0) >= 0 {
		return nil, errors.New("not a text file (it holds zero bytes)")
	}
	d, name := delimRune()
	if d == 0 {
		sample := string(data)
		if len(sample) > 65536 {
			sample = sample[:65536]
		}
		d, name = detectDelim(sample)
	}
	r := csv.NewReader(strings.NewReader(string(data)))
	r.Comma = d
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	recs, err := r.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("parse error: %v", err)
	}
	if len(recs) == 0 {
		return nil, errors.New("no records")
	}
	ds := &dataset{Delim: d, DelimN: name, Source: path}
	if CFG.NoHeader {
		ds.Header = make([]string, len(recs[0]))
		for i := range ds.Header {
			ds.Header[i] = "col" + strconv.Itoa(i+1)
		}
		ds.Rows = recs
	} else {
		ds.Header = recs[0]
		ds.Rows = recs[1:]
	}
	// normalise ragged rows to the header width; fields beyond it get a column of
	// their own, so that no value is lost
	w := len(ds.Header)
	for _, row := range ds.Rows {
		n := len(row)
		for n > len(ds.Header) && strings.TrimSpace(row[n-1]) == "" {
			n--
		}
		switch {
		case n > len(ds.Header):
			ds.Long++
		case len(row) < len(ds.Header):
			ds.Short++
		}
		if n > w {
			w = n
		}
	}
	for i := len(ds.Header); i < w; i++ {
		ds.Header = append(ds.Header, "extra"+strconv.Itoa(i+1))
	}
	for i := range ds.Rows {
		if len(ds.Rows[i]) > w {
			ds.Rows[i] = ds.Rows[i][:w]
		}
		for len(ds.Rows[i]) < w {
			ds.Rows[i] = append(ds.Rows[i], "")
		}
	}
	return ds, nil
}

func (d *dataset) colIndex(name string) int {
	name = strings.TrimSpace(name)
	for i, h := range d.Header {
		if strings.EqualFold(strings.TrimSpace(h), name) {
			return i
		}
	}
	if n, err := strconv.Atoi(name); err == nil {
		if n >= 1 && n <= len(d.Header) {
			return n - 1 // 1-based
		}
		if n >= 0 && n < len(d.Header) {
			return n
		}
	}
	return -1
}

func (d *dataset) cell(row []string, ci int) string {
	if ci >= 0 && ci < len(row) {
		return row[ci]
	}
	return ""
}

var (
	boolRe = regexp.MustCompile(`^(?i)(true|false|yes|no|y|n|0|1)$`)
	dateRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}([T ]\d{2}:\d{2}(:\d{2})?)?`)
)

func colType(d *dataset, ci int) string {
	var nInt, nFloat, nBool, nDate, n int
	for _, r := range d.Rows {
		v := strings.TrimSpace(d.cell(r, ci))
		if v == "" {
			continue
		}
		n++
		if _, e := strconv.ParseInt(v, 10, 64); e == nil {
			nInt++
			continue
		}
		if _, e := strconv.ParseFloat(v, 64); e == nil {
			nFloat++
			continue
		}
		if dateRe.MatchString(v) {
			nDate++
			continue
		}
		if boolRe.MatchString(v) {
			nBool++
		}
	}
	if n == 0 {
		return "empty"
	}
	switch {
	case nInt == n:
		return "integer"
	case nInt+nFloat == n:
		return "numeric"
	case nBool == n:
		return "boolean"
	case nDate == n:
		return "date"
	}
	return "string"
}

func isNumericType(t string) bool { return t == "integer" || t == "numeric" }
