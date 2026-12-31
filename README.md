<h1 align="center">🦉 OCSVLab</h1>

<p align="center"><b>CSV / TSV Data Lab</b><br/>
schema · filter · sort · dedupe · statistics · group-by · data quality · convert</p>

<p align="center">
  <img src="https://img.shields.io/badge/Platform-Linux-0a0a0a?style=flat-square&labelColor=b30000"/>
  <img src="https://img.shields.io/badge/Category-OCore-0a0a0a?style=flat-square&labelColor=b30000"/>
  <img src="https://img.shields.io/badge/License-GPL--3.0--only-0a0a0a?style=flat-square&labelColor=b30000"/>
  <img src="https://img.shields.io/badge/Go-1.21%2B-0a0a0a?style=flat-square&labelColor=b30000"/>
  <img src="https://img.shields.io/badge/Deps-stdlib%20only-0a0a0a?style=flat-square&labelColor=b30000"/>
  <img src="https://img.shields.io/badge/OwlSec-Toolkit-0a0a0a?style=flat-square&labelColor=b30000"/>
  <img src="https://img.shields.io/badge/Version-2.0.0-0a0a0a?style=flat-square&labelColor=b30000"/>
</p>

<p align="center">
  <a href="https://github.com/owlsecx/OCSVLab/releases/tag/v2.0.0"><b>⬇️ Download v2.0.0</b></a> ·
  <a href="https://owlsec.org"><b>owlsec.org</b></a>
</p>

---

> ⚠️ **AUTHORISED USE ONLY** — Use OCSVLab only on data you own or are authorised to handle. It runs fully offline. Unauthorised use is illegal.

---

## 📌 Overview

> 🔓 **OCSVLab is fully open source.** The complete source code is published in this
> repository under the GNU GPL-3.0. Nothing is hidden: read it, build it, audit it.

OCSVLab is a single-binary lab for poking at CSV / TSV files from the terminal.
It auto-detects the delimiter and column types, then lets you preview, project,
filter, sort, de-duplicate, aggregate, profile data quality, and convert to
JSON / Markdown / CSV — either through an interactive TUI or a scriptable CLI.

It is written in **Go with the standard library only** — no modules to fetch, one
static binary to drop onto a box.

---

## 💭 Why I built this

I spend a lot of time staring at CSV exports — scan results, asset inventories,
log dumps — and I didn't want to fire up a notebook or a spreadsheet just to answer
"how many rows, what types, which column is full of nulls, what's the average per
group?" Pandas is overkill on a locked-down box, and `awk` one-liners stop being
fun the moment a field contains a comma. So I wrote OCSVLab to be the thing I
actually reach for: it parses CSV properly, guesses the delimiter and types so I
don't have to, and gives me schema / filter / stats / group-by / quality in one
static Go binary with nothing to install. The data-quality report in particular
came straight out of triage work — it's the first thing I run on a file someone
hands me before I trust a single number in it.

---

## ✨ Features

- **Auto-detection** — delimiter (comma, tab, semicolon, pipe) and column types
  (integer, numeric, bool, date, string).
- **Explore** — schema, row preview, column select/project.
- **Filter** — small expression language: `col op value`, `AND` / `OR`, and the
  operators `==`, `!=`, `~`, `>`, `>=`, `<`, `<=`.
- **Transform** — sort by column (asc/desc), de-duplicate rows.
- **Statistics** — numeric (min/max/mean/median/stdev/p25/p75/sum) and
  categorical (distinct, nulls, top values).
- **Group-by** — count, sum, avg, min, max, distinct aggregates.
- **Data quality** — ragged rows, empty/duplicate columns, null ratios,
  mixed-type columns, duplicate rows.
- **Convert & export** — JSON, Markdown, reselected CSV; TXT/JSON/MD/CSV reports,
  clipboard, history and settings.
- **Robust parsing** — rows with the wrong field count are padded/kept, not dropped.
- **HTML report** with `--save report.html`
- **No value gets lost** — fields beyond the header get a column of their own, short rows are reported

---

## ⚙️ Requirements

- **Linux**
- Prebuilt binary: no dependencies
- From source: Go 1.21 or newer (standard library only)

---

## 📥 Install / Download

**Prebuilt Linux x86-64 binary** — download `OCSVLab` from the
[v2.0.0 release](https://github.com/owlsecx/OCSVLab/releases/tag/v2.0.0):

```bash
chmod +x OCSVLab
./OCSVLab --help
```

**From source:**

```bash
git clone https://github.com/owlsecx/OCSVLab.git
cd OCSVLab
go build -o OCSVLab .
./OCSVLab --help
```

---

## 🚀 Usage

```bash
OCSVLab                                                   # interactive menu
OCSVLab --file data.csv --schema                          # columns, types, row count
OCSVLab --file data.csv --preview -n 20
OCSVLab --file data.csv --select name,score
OCSVLab --file data.csv --filter "city==NYC AND score>90"
OCSVLab --file data.csv --sort score --desc
OCSVLab --file data.csv --dedupe
OCSVLab --file data.csv --stats score
OCSVLab --file data.csv --group city --agg avg --on score
OCSVLab --file data.csv --quality                         # data-quality report
OCSVLab --file data.csv --select name,age --format markdown --out table.md
OCSVLab --file data.csv --quality --save report.json      # save the report
OCSVLab --version
```

`--help` lists every option.

---

## 🗂️ Project layout

A single Go module (`package main`), standard library only:

```
LICENSE
README.md
go.mod
.gitignore
OCSVLab.desktop
app.go
banner.go
cli_mode.go
config_history.go
dataset.go
filter_expressions.go
formatting_stats.go
group_by.go
help_box.go
input_cancellation.go
interactive_modules.go
main.go
quality.go
render.go
settings.go
stats.go
ui_primitives.go
html.go, htmlreport.go   HTML report
```

---

## 🔍 Transparency

OCSVLab is fully open source: the complete code is in this repository, so you can read
exactly what it does. **No telemetry, no analytics, no licence check-in.** It uses only the Go standard library.
Verify it yourself — read the source.

Release signing, GPL compliance and vulnerability reporting:
[**TRUST.md**](https://github.com/owlsecx/owl-os/blob/main/TRUST.md)

---

## 🤝 Feedback and security

Report suspected vulnerabilities privately to **team@owlsec.org**. See the [security policy](https://github.com/owlsecx/owl-os/blob/main/SECURITY.md).

For non-security bugs and suggestions, [open an issue](https://github.com/owlsecx/OCSVLab/issues). Pull requests are welcome.

---

## 📦 Part of OwlSec Toolkit

This tool is part of the [OwlSec collection](https://github.com/owlsecx/owl-os#tools) of 313 open-source tools. [Owl OS 1.0 Security Core](https://owlsec.org) includes 275+ original tools and 100+ industry-standard tools.

🔗 [owlsec.org](https://owlsec.org)

---

## ©️ License

© 2026 Khaled.s.Haddad / Owlsec LLC

Released under the [GNU General Public License v3.0 only](LICENSE) (SPDX: `GPL-3.0-only`).
