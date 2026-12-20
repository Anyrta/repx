<div align="center">

```text
╦═╗┌─┐┌─┐─┐ ┬
╠╦╝├┤ ├─┘┌┴┬┘
╩╚═└─┘┴  ┴ └─  v2.1.0
```

**Fast, safe, zero-dependency line-by-line text transformer written in Go.**

Replace brittle `sed` + `grep` + `awk` chains with a single readable command, predictable execution order, and cross-platform atomic file editing.

<p align="center">
  <a href="https://github.com/Anyrta/repx/releases/tag/v2.1.0"><img src="https://img.shields.io/badge/release-v2.1.0-blue.svg?style=flat-square" alt="Release"></a>
  <a href="https://go.dev/"><img src="https://img.shields.io/badge/go-1.22%2B-00ADD8.svg?style=flat-square&logo=go&logoColor=white" alt="Go Version"></a>
  <a href="https://github.com/Anyrta/repx/blob/main/LICENSE"><img src="https://img.shields.io/github/license/Anyrta/repx?style=flat-square" alt="License"></a>
  <img src="https://img.shields.io/badge/platform-linux%20%7C%20macOS%20%7C%20windows%20%7C%20termux-lightgrey?style=flat-square" alt="Platform">
  <img src="https://img.shields.io/badge/dependencies-0-success?style=flat-square" alt="Zero Dependencies">
</p>

<p align="center">
  <a href="#-installation">Installation</a> •
  <a href="#-why-repx">Why repx?</a> •
  <a href="#-cli-reference">CLI Reference</a> •
  <a href="#-execution-pipeline">Pipeline Order</a> •
  <a href="#-real-world-recipes">Recipes</a> •
  <a href="https://github.com/Anyrta/repx/wiki">Wiki</a>
</p>

</div>

---

## ✨ Features

* **Literal-first, Regex on demand:** Search, replace, and filter plain text without escaping slashes (`/`) or special characters—or enable Go regular expressions with **`-E` / `--regexp`**.
* **All-in-one pipeline:** Combine trimming, filtering (`--keep`/`--drop`), order-preserving deduplication (`--dedup`), case conversion, find-and-replace, prefix/suffix injection, and line templating (`-t`) in **one process**.
* **`anew`-style append mode (`-a`):** Append only new, unique lines to a target file while simultaneously streaming them to `stdout` for downstream piping.
* **Safe, atomic file editing:** Built-in dry-run preview (`-n`), in-place replacement (`-i`) via temporary files, and automatic `.bak` backups (`-b`) that behave identically across Linux, macOS, Windows, and Android Termux.
* **Pipeline-friendly logging:** All banners and status messages (`[INF]`, `[OK]`, `[WRN]`, `[ERR]`, `[DBG]`) go strictly to `stderr`. Use `-q` / `--silent` for completely clean automation.
* **Zero runtime dependencies:** Single static binary built purely with the Go standard library.

---

## 🚀 Installation

### Using `go install` (Recommended)
```bash
go install github.com/Anyrta/repx/v2@latest
```

### Build from Source (Linux / macOS / Termux)
```bash
git clone https://github.com/Anyrta/repx.git
cd repx
go build -o repx .
```

Optional — move the binary into your `PATH`:
```bash
# Linux / macOS
sudo mv repx /usr/local/bin/

# Android Termux
mv repx $PREFIX/bin/
```

Verify installation:
```bash
repx -V
# repx v2.1.0
```

---

## 🤔 Why `repx`?

Traditional Unix tools (`sed`, `grep`, `awk`) are universal and powerful, but chaining them for everyday line transformation creates fragile, hard-to-read commands.

### Side-by-Side Comparison

**Classic Unix chain (5 separate processes):**
```bash
subfinder -d target.com -silent \
  | sed 's/^[[:space:]]*//;s/[[:space:]]*$//' \
  | grep -v '^$' \
  | grep -vE '(dev\.|staging\.)' \
  | awk '!seen[$0]++' \
  | sed 's/^/https:\/\//' \
  | httpx -silent
```

**With `repx` (1 process, readable flags):**
```bash
subfinder -d target.com -silent \
  | repx -q --trim --skip-empty --drop "dev." --drop "staging." --dedup -af "https://" \
  | httpx -silent
```

### Quick Cheat Sheet

| Task | `sed` / `grep` / `awk` | `repx` |
| :--- | :--- | :--- |
| Literal replace with `/` | `sed 's/http:\/\//https:\/\//g'` | `repx -s "http://" -r "https://"` |
| Regex replace | `sed -E 's/[0-9]+/NUM/g'` | `repx -E -s '[0-9]+' -r 'NUM'` |
| Case-insensitive replace | `sed 's/foo/bar/Ig'` *(GNU only)* | `repx -I -s "foo" -r "bar"` |
| Order-preserving dedup | `awk '!seen[$0]++'` | `repx --dedup` |
| Keep + drop filters | `grep "api" \| grep -v "dev"` | `repx --keep "api" --drop "dev"` |
| Append unique lines | `anew targets.txt` *(external tool)* | `repx -a targets.txt` |
| Numbered templating | `awk '{print NR ": https://" $0}'` | `repx -t "{n}: https://{line}"` |
| Safe in-place + backup | `sed -i.bak ...` *(GNU vs BSD differs)* | `repx file.txt -i -b ...` |

> Read the full comparison in the [**Why repx? Wiki Page**](https://github.com/Anyrta/repx/wiki/Why-repx).

---

## 📖 CLI Reference

```text
Usage: repx [file...] [options]
   or: cat [file] | repx [options]
```

### General & Logging
| Flag | Alias | Description |
| :--- | :--- | :--- |
| `-h` | `--help` | Display help message and exit |
| `-V` | `--version` | Display version information (`repx v2.1.0`) |
| `-v` | `--verbose` | Print per-line debug transformations (`[DBG]`) to `stderr` |
| `-q` | `--quiet`, `--silent` | Suppress banner and status logs |
| `--` | — | End of options (treat all remaining arguments as filenames) |

### Transformation & Filtering
| Flag | Alias | Description |
| :--- | :--- | :--- |
| `-s <text>` | `--select <text>` | Text (or regex with `-E`) to search for; must not be empty |
| `-r <text>` | `--replace <text>` | Replacement text; pass `""` to delete matched text |
| `-I` | `--ignore-case` | Case-insensitive search, replace, filtering, and deduplication |
| `-E` | `--regexp` | Interpret `-s`, `--keep`, and `--drop` as Go regular expressions |
| `--keep <text>` | — | Only keep lines matching `<text>` (repeatable) |
| `--drop <text>` | — | Drop lines matching `<text>` (repeatable) |
| `--dedup` | — | Remove duplicate lines while preserving original order |
| `--trim` | — | Trim leading and trailing whitespace on each line |
| `--skip-empty` | — | Leave empty lines untouched |
| `--upper` | — | Convert lines to uppercase |
| `--lower` | — | Convert lines to lowercase |
| `-af <text>` | `--add-first <text>` | Prepend `<text>` to each line |
| `-ae <text>` | `--add-end <text>` | Append `<text>` to each line |
| `-t <tpl>` | `--template <tpl>` | Format output using `{line}` and `{n}` placeholders |

### File Output & Safety
| Flag | Alias | Description |
| :--- | :--- | :--- |
| `-a <file>` | `--append <file>` | Append only new unique lines to `<file>` and print them to `stdout` |
| `-o <file>` | `--output <file>` | Write output to `<file>` (single input source only) |
| `-i` | `--in-place` | Edit input file(s) atomically in place |
| `-b` | `--backup` | Create a `.bak` backup copy before modifying target file(s) |
| `-n` | `--dry-run` | Preview transformed output without modifying any files |

> **Flag Validation Rules:**
> * Each `-s` must have a matching `-r`.
> * `-a` / `--append` cannot be combined with `-i` / `--in-place` or `-o` / `--output`.
> * `-i` / `--in-place` requires at least one input file and cannot be used with `-o` / `--output`.

---

## ⚙️ Execution Pipeline

Every line processed by `repx` flows through a **single, deterministic sequence**:

```text
Input Line
  │
  ▼
1. --trim               Remove leading/trailing whitespace
  │
  ▼
2. --skip-empty         Leave empty lines untouched
  │
  ▼
3. --keep / --drop      Filter lines (literal or -E regex)
  │
  ▼
4. --dedup              Drop duplicate lines (order-preserving)
  │
  ▼
5. --upper / --lower    Convert character case
  │
  ▼
6. -s / -r              Find & replace (literal or -E regex)
  │
  ▼
7. -af / -ae            Add prefix (-af) and suffix (-ae)
  │
  ▼
8. -t                   Render template placeholders ({line}, {n})
  │
  ▼
Output Line (stdout / file / -a append)
```

---

## 💡 Real-World Recipes

### 1. Recon & Bug Hunting Pipeline (with `anew`-style Append)
Continuously feed newly discovered subdomains into `targets.txt` while immediately probing **only the new ones**:
```bash
subfinder -d target.com -silent \
  | repx -q --trim --skip-empty --drop "dev." --drop "staging." -a targets.txt \
  | httpx -silent
```

### 2. Regex Masking & Log Normalization
Replace all numeric IDs and IPv4 octets using `-E`:
```bash
cat access.log | repx -E -s '[0-9]+\.[0-9]+\.[0-9]+\.[0-9]+' -r '[REDACTED_IP]'
```

### 3. Batch-Generate Commands with `-t`
Turn a raw host list into numbered shell commands:
```bash
cat hosts.txt | repx --trim --skip-empty -t "echo '[{n}] Probing {line}'; curl -sI https://{line} | head -n 1"
```

### 4. Safe Configuration Updates (Preview → Apply with Backup)
```bash
# Step 1: Preview changes safely
repx config.env -i -n -s "localhost:8080" -r "api.example.com"

# Step 2: Apply in-place and keep config.env.bak
repx config.env -i -b -s "localhost:8080" -r "api.example.com"
```

### 5. Handling Filenames Starting with `-`
Use `--` to stop option parsing:
```bash
repx -af "https://" -- -targets.txt
```

---

## 🏗️ Project Architecture

```text
repx/
├── main.go                 # Application entrypoint
├── internal/
│   ├── cli/
│   │   ├── cli.go          # Flag parsing, validation, stream/in-place/output/append runners
│   │   └── logger.go       # Version constant, ASCII banner, stderr logger, help text
│   ├── fileutil/           # Atomic temp-file creation and backup copy helpers
│   └── processor/
│       └── processor.go    # Core line transformation engine & regex compilation
├── go.mod
└── LICENSE
```

### Running Tests & Checks
```bash
go test -v ./...
go vet ./...
go build -o repx .
```

---

## 📚 Documentation

* [**Wiki Home**](https://github.com/Anyrta/repx/wiki)
* [**Why `repx`? (Comparison Guide)**](https://github.com/Anyrta/repx/wiki/Why-repx)
* [**Migration Guide (v1 Bash → v2 Go)**](https://github.com/Anyrta/repx/wiki/Migration-Guide)
* [**Releases & Changelogs**](https://github.com/Anyrta/repx/releases)

---

## 📄 License

Distributed under the MIT License. See [`LICENSE`](LICENSE) for more information.

<div align="center">
  <sub>Built with Go by <a href="https://github.com/Anyrta">Anyrta</a>.</sub>
</div>