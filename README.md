# repx

```text
╦═╗┌─┐┌─┐─┐ ┬
╠╦╝├┤ ├─┘┌┴┬┘
╩╚═└─┘┴  ┴ └─  v1.0.0

        fast & safe line text transformer
```

**repx** is a fast, zero-dependency Bash CLI tool for safe line-by-line text manipulation. Built for clean Unix piping, safe in-place editing, and predictable monochrome output.

## Features

- **Zero dependencies** — Pure Bash, works out of the box on Linux and macOS.
- **Pipe-friendly** — Banners and status logs (`[INF]`, `[OK]`, `[WRN]`, `[ERR]`, `[DBG]`) go strictly to `stderr`, keeping `stdout` clean for pipelines.
- **Safe in-place editing** — Uses atomic temp files (`mktemp` + `mv`) so input and output can safely be the same file.
- **Backup & dry-run** — Preview changes with `-n/--dry-run` or create `.bak` backups with `-b/--backup`.
- **Flexible matching** — Literal find-and-replace, empty replacements to delete text, case-insensitive mode (`-I`), whitespace trimming (`--trim`), and `--skip-empty`.
- **Monochrome output** — Clean, readable logs without ANSI color clutter.
- **End-of-options support** — Safely handle filenames starting with `-` using `--`.

## Installation

```bash
git clone https://github.com/Anyrta/repx.git
cd repx
chmod +x src/repx
```

### Quick Install (Linux / macOS / Termux)

```bash
curl -sSL [https://raw.githubusercontent.com/Anyrta/repx/main/install.sh](https://raw.githubusercontent.com/Anyrta/repx/main/install.sh) | bash
```

*(Optional)* Symlink to run `repx` globally:

```bash
sudo ln -s "$(pwd)/src/repx" /usr/local/bin/repx
```

To uninstall:

```bash
sudo rm -f /usr/local/bin/repx
```

## Usage

```text
Usage: repx [file] [options]
   or: cat [file] | repx [options]
```

### Examples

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

# Safe in-place edit with backup
repx targets.txt -i -b -s "http://" -r "https://"

# Preview changes without modifying the file
repx targets.txt -i -n -s "http://" -r "https://"

# Clean whitespace and skip empty lines
cat data.txt | repx --trim --skip-empty -af "- "

# Silent mode for clean piping into other tools
cat subs.txt | repx --silent -af "https://" | httpx

# Handle filenames starting with a dash
repx -af "> " -- -weird-file.txt
```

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
| `-I` | `--ignore-case` | Case-insensitive search and replace |
| `-o` | `--output <file>` | Write output to `<file>` (default: `stdout`) |
| `-i` | `--in-place` | Edit the input file directly |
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
