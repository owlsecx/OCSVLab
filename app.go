// OCSVLab — CSV / TSV Data Lab
// Schema, preview, select, filter, sort, dedupe, stats, group-by,
// data-quality reports, and conversion to JSON / Markdown / CSV.
// Interactive TUI plus a pipeline-friendly CLI. Standard library only.
//
// Author  : khaled.s.haddad
// Website : owlsec.org
// License : GPL-3.0
// Go      : 1.21+

package main

import (
	"path/filepath"
	"strconv"
)

const (
	appName    = "OCSVLab"
	appVersion = "1.0.1"
	appAuthor  = "khaled.s.haddad"
	appWebsite = "owlsec.org"
	appTagline = "CSV / TSV Data Lab"
	appModules = "Schema │ Filter │ Select │ Sort │ Stats │ Group-By │ Quality"
	bannerWord = "OCSVLAB"
)

type Config struct {
	Delim      string `json:"delimiter"`
	Preview    int    `json:"preview_rows"`
	NoHeader   bool   `json:"no_header"`
	MaxWidth   int    `json:"max_col_width"`
	SaveDir    string `json:"save_dir"`
	Clipboard  bool   `json:"clipboard"`
	MaxHistory int    `json:"max_history"`
	UTC        bool   `json:"utc_timestamps"`
}

func defaultConfig() Config {
	return Config{Delim: "auto", Preview: 20, MaxWidth: 28, SaveDir: filepath.Join(homeDir, "Documents"), Clipboard: true, MaxHistory: 500}
}

func (c *Config) sanitize() {
	c.Preview = max(1, min(c.Preview, 1000))
	c.MaxWidth = max(8, min(c.MaxWidth, 120))
	if c.Delim == "" {
		c.Delim = "auto"
	}
}

func toolSettings() []setting {
	return []setting{
		{"Delimiter", func() string { return CFG.Delim }, func() {
			CFG.Delim = map[string]string{"auto": "comma", "comma": "tab", "tab": "semicolon", "semicolon": "pipe", "pipe": "auto"}[CFG.Delim]
		}},
		{"Preview rows", func() string { return strconv.Itoa(CFG.Preview) }, func() {
			CFG.Preview = askInt("Preview rows", CFG.Preview, 1, 1000)
		}},
		{"First row is header", func() string { return onOff(!CFG.NoHeader) }, func() { CFG.NoHeader = !CFG.NoHeader }},
		{"Max column width", func() string { return strconv.Itoa(CFG.MaxWidth) }, func() {
			CFG.MaxWidth = askInt("Max column width", CFG.MaxWidth, 8, 120)
		}},
	}
}

func delimRune() (rune, string) {
	switch CFG.Delim {
	case "tab":
		return '\t', "tab"
	case "semicolon":
		return ';', "semicolon"
	case "pipe":
		return '|', "pipe"
	case "comma":
		return ',', "comma"
	}
	return 0, "auto"
}
