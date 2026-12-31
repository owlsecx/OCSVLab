package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"unicode/utf8"
	"unsafe"
)

func cliUsage() {
	u := cliUsageWriter{}
	u.Title()
	u.P("Usage: OCSVLab --file FILE [ACTION] [OPTIONS]        (no arguments = interactive menu)")
	u.H("Actions")
	u.F("--schema", "Columns, types and row count")
	u.F("--preview", "First rows (with -n)")
	u.F("--select COLS", "Keep columns (comma separated)")
	u.F("--filter EXPR", "Rows matching an expression")
	u.F("--sort COL", "Sort by a column (--desc)")
	u.F("--dedupe", "Remove duplicate rows")
	u.F("--stats COL", "Statistics for one column")
	u.F("--group COL --agg FN --on COL2", "Group-by aggregate")
	u.F("--quality", "Data-quality report")
	u.H("Options")
	u.F("--file PATH", "CSV/TSV input")
	u.F("--delim D", "comma|tab|semicolon|pipe|auto")
	u.F("--no-header", "Treat the first row as data")
	u.F("-n, --rows N", "Preview row count")
	u.F("--format FMT", "Output format: csv|tsv|json|markdown")
	u.F("--out FILE", "Write the result rows to a file")
	u.H("Output")
	u.F("--json", "Print the report as JSON")
	u.F("--save FILE", "Save as .txt .json .md .csv .html")
	u.F("--no-color", "Disable ANSI colours")
	u.F("--version", "Show version")
}

func cliMain(args []string) int {
	fs := flag.NewFlagSet(appName, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var (
		file, selectC, filterE, sortC, statsC, group, agg, on, format, out, delim, saveFile string
		schema, preview, dedupeF, quality, desc, noHeader, jsonOut, noCol, ver, help        bool
		rows                                                                                int
	)
	fs.StringVar(&file, "file", "", "")
	fs.StringVar(&file, "f", "", "")
	fs.BoolVar(&schema, "schema", false, "")
	fs.BoolVar(&preview, "preview", false, "")
	fs.StringVar(&selectC, "select", "", "")
	fs.StringVar(&filterE, "filter", "", "")
	fs.StringVar(&sortC, "sort", "", "")
	fs.BoolVar(&dedupeF, "dedupe", false, "")
	fs.StringVar(&statsC, "stats", "", "")
	fs.StringVar(&group, "group", "", "")
	fs.StringVar(&agg, "agg", "count", "")
	fs.StringVar(&on, "on", "", "")
	fs.BoolVar(&quality, "quality", false, "")
	fs.BoolVar(&desc, "desc", false, "")
	fs.StringVar(&format, "format", "", "")
	fs.StringVar(&out, "out", "", "")
	fs.StringVar(&delim, "delim", "", "")
	fs.BoolVar(&noHeader, "no-header", false, "")
	fs.IntVar(&rows, "rows", 0, "")
	fs.IntVar(&rows, "n", 0, "")
	fs.BoolVar(&jsonOut, "json", false, "")
	fs.StringVar(&saveFile, "save", "", "")
	fs.BoolVar(&noCol, "no-color", false, "")
	fs.BoolVar(&ver, "version", false, "")
	fs.BoolVar(&help, "help", false, "")
	fs.BoolVar(&help, "h", false, "")
	pos, err := parseArgs(fs, args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			cliUsage()
			return 0
		}
		return cliFail(err.Error())
	}
	if noCol || jsonOut {
		noColor = true
	}
	if help {
		cliUsage()
		return 0
	}
	if ver {
		fmt.Println(appName, appVersion)
		return 0
	}
	if delim != "" {
		CFG.Delim = delim
	}
	if noHeader {
		CFG.NoHeader = true
	}
	if rows > 0 {
		CFG.Preview = rows
	}
	if file == "" && len(pos) > 0 {
		file = pos[0]
	}
	if file == "" {
		return cliFail("--file FILE is required")
	}
	d, err := loadDataset(cleanPath(file))
	if err != nil {
		return cliFinish(nil, err, jsonOut, "")
	}
	current = d
	// subset-producing actions share output handling
	emit := func(r *Report, header []string, subset [][]string) int {
		if out != "" || format != "" {
			var content string
			switch format {
			case "json":
				content = toJSON(header, subset)
			case "markdown", "md":
				content = toMarkdown(header, subset, 0)
			case "tsv":
				content = writeDelimited(header, subset, '\t')
			default:
				content = writeDelimited(header, subset, ',')
			}
			if out != "" {
				if err := os.WriteFile(cleanPath(out), []byte(content), 0o644); err != nil {
					return cliFinish(nil, err, jsonOut, "")
				}
				if !jsonOut {
					okMsg(fmt.Sprintf("Wrote %d rows → %s", len(subset), out))
				}
			} else {
				fmt.Print(content)
				return 0
			}
		}
		return cliFinish(r, nil, jsonOut, saveFile)
	}
	switch {
	case preview:
		h, pr := previewTable(d.Header, d.Rows, CFG.Preview)
		r := newReport("Preview", file)
		r.SetTable(h, pr)
		if format != "" || out != "" {
			return emit(r, h, pr)
		}
		return cliFinish(r, nil, jsonOut, saveFile)
	case selectC != "":
		var idx []int
		var hdr []string
		for _, c := range strings.Split(selectC, ",") {
			ci := d.colIndex(strings.TrimSpace(c))
			if ci < 0 {
				return cliFail("unknown column: " + c)
			}
			idx = append(idx, ci)
			hdr = append(hdr, d.Header[ci])
		}
		var subset [][]string
		for _, row := range d.Rows {
			nr := make([]string, len(idx))
			for k, ci := range idx {
				nr[k] = d.cell(row, ci)
			}
			subset = append(subset, nr)
		}
		r := newReport("Select", file)
		r.AddHL("Columns", strconv.Itoa(len(idx)))
		ph, pr := previewTable(hdr, subset, CFG.Preview)
		r.SetTable(ph, pr)
		return emit(r, hdr, subset)
	case filterE != "":
		preds, join, err := parseFilter(d, filterE)
		if err != nil {
			return cliFail(err.Error())
		}
		subset := d.filter(preds, join)
		r := newReport("Filter", file)
		r.Add("Expression", filterE)
		r.AddHL("Matched", fmt.Sprintf("%d of %d", len(subset), len(d.Rows)))
		ph, pr := previewTable(d.Header, subset, CFG.Preview)
		r.SetTable(ph, pr)
		return emit(r, d.Header, subset)
	case sortC != "":
		ci := d.colIndex(sortC)
		if ci < 0 {
			return cliFail("unknown column: " + sortC)
		}
		subset := sortRows(d, ci, isNumericType(colType(d, ci)), desc)
		r := newReport("Sort", file)
		r.AddHL("Sorted by", d.Header[ci])
		ph, pr := previewTable(d.Header, subset, CFG.Preview)
		r.SetTable(ph, pr)
		return emit(r, d.Header, subset)
	case dedupeF:
		subset := dedupe(d.Rows)
		r := newReport("Dedupe", file)
		r.AddHL("Rows", fmt.Sprintf("%d → %d", len(d.Rows), len(subset)))
		ph, pr := previewTable(d.Header, subset, CFG.Preview)
		r.SetTable(ph, pr)
		return emit(r, d.Header, subset)
	case statsC != "":
		ci := d.colIndex(statsC)
		if ci < 0 {
			return cliFail("unknown column: " + statsC)
		}
		return cliFinish(columnStats(d, ci), nil, jsonOut, saveFile)
	case group != "":
		gc := d.colIndex(group)
		if gc < 0 {
			return cliFail("unknown column: " + group)
		}
		aggCol := -1
		if on != "" {
			if aggCol = d.colIndex(on); aggCol < 0 {
				return cliFail("unknown column: " + on)
			}
		}
		r, _ := groupBy(d, gc, aggCol, agg)
		return cliFinish(r, nil, jsonOut, saveFile)
	case quality:
		return cliFinish(qualityReport(d), nil, jsonOut, saveFile)
	default:
		return cliFinish(schemaReport(d), nil, jsonOut, saveFile)
	}
}

const (
	cRed     = "\033[91m"
	cGreen   = "\033[92m"
	cYellow  = "\033[93m"
	cCyan    = "\033[96m"
	cWhite   = "\033[97m"
	cBold    = "\033[1m"
	cReset   = "\033[0m"
	cMagenta = "\033[95m"
	cBlue    = "\033[94m"
	cDim     = "\033[2m"
	cOrange  = "\033[38;5;214m"

	cursorHide = "\033[?25l"
	cursorShow = "\033[?25h"
	eraseLine  = "\033[2K"
)

var (
	stdoutTTY = isTTY(os.Stdout)
	noColor   = os.Getenv("NO_COLOR") != "" || !stdoutTTY
	ansiRe    = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z]`)
)

func isTTY(f *os.File) bool {
	fi, err := f.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}

func color(text string, clrs ...string) string {
	if noColor || len(clrs) == 0 {
		return text
	}
	return strings.Join(clrs, "") + text + cReset
}

// stripANSI removes escape codes so widths can be measured.
func stripANSI(s string) string { return ansiRe.ReplaceAllString(s, "") }

func visLen(s string) int { return utf8.RuneCountInString(stripANSI(s)) }

func padRight(s string, n int) string {
	if d := n - visLen(s); d > 0 {
		return s + strings.Repeat(" ", d)
	}
	return s
}

func padLeft(s string, n int) string {
	if d := n - visLen(s); d > 0 {
		return strings.Repeat(" ", d) + s
	}
	return s
}

func trunc(s string, n int) string {
	r := []rune(s)
	if n < 2 || len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}

func firstNonEmpty(s ...string) string {
	for _, x := range s {
		if x != "" {
			return x
		}
	}
	return ""
}

func clearScreen() {
	if stdoutTTY {
		fmt.Print("\033[H\033[2J\033[3J")
	}
}

type winsize struct{ Row, Col, Xpixel, Ypixel uint16 }

func terminalWidth() int {
	ws := &winsize{}
	for _, fd := range []uintptr{os.Stdout.Fd(), os.Stdin.Fd(), os.Stderr.Fd()} {
		r, _, _ := syscall.Syscall(syscall.SYS_IOCTL, fd, uintptr(syscall.TIOCGWINSZ), uintptr(unsafe.Pointer(ws)))
		if r == 0 && ws.Col > 0 {
			return int(ws.Col)
		}
	}
	if c, err := strconv.Atoi(os.Getenv("COLUMNS")); err == nil && c > 0 {
		return c
	}
	return 80
}

func lineWidth() int { return min(terminalWidth(), 70) }
