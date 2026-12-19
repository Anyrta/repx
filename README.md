# repx

[![Bash CI](https://github.com/Anyrta/repx/actions/workflows/ci.yml/badge.svg)](https://github.com/Anyrta/repx/actions/workflows/ci.yml)
[![Version](https://img.shields.io/badge/version-v1.2.0-blue.svg)](https://github.com/Anyrta/repx/releases)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

```text
╦═╗┌─┐┌─┐─┐ ┬
╠╦╝├┤ ├─┘┌┴┬┘
╩╚═└─┘┴  ┴ └─  v1.2.0

        fast & safe line text transformer
```

**repx** is a zero-dependency Bash CLI tool for fast, safe line-by-line text transformation. It is designed to replace messy `sed`/`awk` one-liners with clean, readable flags, safe in-place editing, and pipe-friendly monochrome output.

## Features

- **Zero dependencies** — Pure Bash (4+ required for `--dedup`).
- **Pipe-friendly** — Banners and status logs (`[INF]`, `[OK]`, `[WRN]`, `[ERR]`, `[DBG]`) go strictly to `stderr`, keeping `stdout` clean for Unix pipelines.
- **Safe in-place editing** — Uses atomic temp files (`mktemp` + `mv`) with multi-file support (`*.txt`), `.bak` backups (`-b`), and dry-run previews (`-n`).
- **Line templating** — Format output with `{line}` and `{n}` placeholders (`-t`).
- **Order-preserving deduplication** — Remove duplicate lines without sorting (`--dedup`).
- **Filtering & casing** — Filter with `--keep`/`--drop`, trim whitespace (`--trim`), skip blank lines (`--skip-empty`), and convert case (`--upper`/`--lower`).
- **Monochrome output** — Clean, readable logs without ANSI color clutter.
- **End-of-options support** — Safely process filenames starting with `-` using `--`.

## Installation

### Quick Install (Linux / Termux / macOS)

```bash
curl -sSL https://raw.githubusercontent.com/Anyrta/repx/main/install.sh | bash
```

### Manual Install

```bash
git clone https://github.com/Anyrta/repx.git
cd repx
chmod +x src/repx
sudo ln -s "$(pwd)/src/repx" /usr/local/bin/repx
```

To uninstall:

```bash
sudo rm -f /usr/local/bin/repx
```

## Usage

```text
Usage: repx [file...] [options]
   or: cat [file] | repx [options]
```

### Common Examples

```bash
# Show help or version
repx -h
repx -V

# Add prefix and suffix via pipe
printf "example.com\ntest.com\n" | repx -af "https://" -ae "/api"

# Replace and delete text (empty -r deletes matched text)
echo "foo bar baz" | repx -s "bar" -r "qux" -s " baz" -r ""

# Case-insensitive replacement
echo "Hello hello HELLO" | repx -I -s "hello" -r "hi"

# Format lines with a template ({line} and {n})
printf "alpha\nbeta\n" | repx -t "{n}: https://{line}"

# Remove duplicates while preserving original order
printf "b\na\nb\nc\na\n" | repx --dedup

# Filter lines before transforming
printf "api.example.com\ndev.example.com\nadmin.test.com\n" | repx --keep "example.com" --drop "dev."

# Convert case, trim whitespace, and skip empty lines
cat data.txt | repx --trim --skip-empty --lower -af "- "

# Safe multi-file in-place edit with backups
repx *.txt -i -b -s "http://" -r "https://"

# Preview changes without modifying any file
repx targets.txt -i -n -s "http://" -r "https://"

# Silent mode for clean piping into other tools
cat subs.txt | repx --silent -af "https://" | httpx

# Handle filenames starting with a dash
repx -af "> " -- -weird-file.txt
```

### Execution Order

When combining multiple flags, `repx` processes each line in this exact order:

1. `--trim` — Remove leading and trailing whitespace
2. `--skip-empty` — Skip empty lines
3. `--keep` / `--drop` — Filter lines
4. `--dedup` — Remove duplicates (preserving order)
5. `--upper` / `--lower` — Convert case
6. `-s` / `-r` — Find and replace
7. `-af` / `-ae` — Add prefix and suffix
8. `-t` — Apply template (`{line}` and `{n}`)

## Options

| Flag | Long Flag | Description |
| :--- | :--- | :--- |
| `-h` | `--help` | Display help message |
| `-V` | `--version` | Display version information |
| `-v` | `--verbose` | Display verbose processing logs (`[DBG]`) |
| `-q` | `--quiet`, `--silent` | Silent mode, suppress banner and status logs |
| `-af` | `--add-first <text>` | Prepend `<text>` to each line |
| `-ae` | `--add-end <text>` | Append `<text>` to each line |
| `-s` | `--select <text>` | Text to search for (must not be empty) |
| `-r` | `--replace <text>` | Replacement text (`""` to delete) |
| `-t` | `--template <tpl>` | Format line using `{line}` and `{n}` placeholders |
| `-I` | `--ignore-case` | Case-insensitive search, replace, and filters |
| | `--keep <text>` | Only keep lines containing `<text>` |
| | `--drop <text>` | Drop lines containing `<text>` |
| | `--dedup` | Remove duplicate lines while preserving order |
| | `--upper` | Convert each line to uppercase |
| | `--lower` | Convert each line to lowercase |
| `-o` | `--output <file>` | Write output to `<file>` (single input only) |
| `-i` | `--in-place` | Edit input file(s) directly |
| `-b` | `--backup` | Create a `.bak` backup before overwriting |
| `-n` | `--dry-run` | Preview output without modifying any file |
| | `--trim` | Trim leading and trailing whitespace on each line |
| | `--skip-empty` | Leave empty lines untouched |
| `--` | | End of options (treat remaining args as filenames) |

## Development

Run the functional test suite:

```bash
chmod +x tests/test_repx.sh
./tests/test_repx.sh
```

Lint with ShellCheck:

```bash
shellcheck src/repx tests/test_repx.sh
```

## License

Released under the [MIT License](LICENSE).