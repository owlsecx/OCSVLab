package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type predicate struct {
	col int
	op  string
	val string
}

var condRe = regexp.MustCompile(`^\s*(.+?)\s*(>=|<=|!=|==|=|~|>|<)\s*(.*?)\s*$`)

func parseFilter(d *dataset, expr string) ([]predicate, string, error) {
	join := "AND"
	parts := regexp.MustCompile(`\s+(?i:AND)\s+`).Split(expr, -1)
	if len(parts) == 1 {
		if orParts := regexp.MustCompile(`\s+(?i:OR)\s+`).Split(expr, -1); len(orParts) > 1 {
			parts = orParts
			join = "OR"
		}
	}
	var preds []predicate
	for _, p := range parts {
		m := condRe.FindStringSubmatch(p)
		if m == nil {
			return nil, "", fmt.Errorf("cannot parse condition %q (use: column op value)", p)
		}
		ci := d.colIndex(m[1])
		if ci < 0 {
			return nil, "", fmt.Errorf("unknown column %q", m[1])
		}
		op := m[2]
		if strings.ContainsAny(m[3][:min(1, len(m[3]))], "<>=!~") {
			return nil, "", fmt.Errorf("cannot parse condition %q (one operator: = != > < >= <= ~)", p)
		}
		if op == "=" {
			op = "=="
		}
		preds = append(preds, predicate{ci, op, strings.Trim(m[3], `"'`)})
	}
	return preds, join, nil
}

func evalPred(cell string, p predicate) bool {
	cell = strings.TrimSpace(cell)
	switch p.op {
	case "==":
		return strings.EqualFold(cell, p.val)
	case "!=":
		return !strings.EqualFold(cell, p.val)
	case "~":
		return strings.Contains(strings.ToLower(cell), strings.ToLower(p.val))
	case ">", "<", ">=", "<=":
		a, e1 := strconv.ParseFloat(cell, 64)
		b, e2 := strconv.ParseFloat(p.val, 64)
		if e1 == nil && e2 == nil {
			switch p.op {
			case ">":
				return a > b
			case "<":
				return a < b
			case ">=":
				return a >= b
			case "<=":
				return a <= b
			}
		}
		// fall back to string comparison
		switch p.op {
		case ">":
			return cell > p.val
		case "<":
			return cell < p.val
		case ">=":
			return cell >= p.val
		case "<=":
			return cell <= p.val
		}
	}
	return false
}

func (d *dataset) filter(preds []predicate, join string) [][]string {
	var out [][]string
	for _, r := range d.Rows {
		match := join == "AND"
		for _, p := range preds {
			ok := evalPred(d.cell(r, p.col), p)
			if join == "AND" {
				match = match && ok
			} else {
				match = match || ok
			}
		}
		if match {
			out = append(out, r)
		}
	}
	return out
}
