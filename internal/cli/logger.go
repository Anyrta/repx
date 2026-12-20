package cli

import (
	"fmt"
	"os"
)

const Version = "2.1.0"

type Logger struct {
	Quiet   bool
	Verbose bool
}

func (l Logger) Inf(msg string) {
	if !l.Quiet {
		fmt.Fprintf(os.Stderr, "[INF] %s\n", msg)
	}
}

func (l Logger) Ok(msg string) {
	if !l.Quiet {
		fmt.Fprintf(os.Stderr, "[OK]  %s\n", msg)
	}
}

func (l Logger) Wrn(msg string) {
	if !l.Quiet {
		fmt.Fprintf(os.Stderr, "[WRN] %s\n", msg)
	}
}

func (l Logger) Err(msg string) {
	fmt.Fprintf(os.Stderr, "[ERR] %s\n", msg)
}

func (l Logger) Dbg(msg string) {
	if l.Verbose && !l.Quiet {
		fmt.Fprintf(os.Stderr, "[DBG] %s\n", msg)
	}
}

func (l Logger) Banner() {
	if l.Quiet {
		return
	}
	fmt.Fprintf(os.Stderr, `
╦═╗┌─┐┌─┐─┐ ┬
╠╦╝├┤ ├─┘┌┴┬┘
╩╚═└─┘┴  ┴ └─  v%s

        fast & safe line text transformer

`, Version)
}

func (l Logger) Help() {
	l.Banner()
	fmt.Fprintf(os.Stderr, `Usage: repx [file...] [options]
   or: cat [file] | repx [options]

Options:
  -h,  --help              Display this help message
  -V,  --version           Display version information
  -v,  --verbose           Display verbose processing logs
  -q,  --quiet, --silent   Silent mode, suppress banner and status logs
  -af, --add-first <text>  Add <text> at the beginning of each line
  -ae, --add-end   <text>  Add <text> at the end of each line
  -s,  --select    <text>  Text or regex pattern to be replaced (must not be empty)
  -r,  --replace   <text>  Replacement text (can be empty "" to delete text)
  -t,  --template  <tpl>   Format line with placeholders: {line} and {n}
  -I,  --ignore-case       Case-insensitive search, replace, and filters
  -E,  --regexp            Treat -s, --keep, and --drop as regular expressions
       --keep      <text>  Only keep lines containing <text>
       --drop      <text>  Drop lines containing <text>
       --dedup             Remove duplicate lines while preserving order
       --upper             Convert each line to uppercase
       --lower             Convert each line to lowercase
  -a,  --append    <file>  Append only new unique lines to <file> (and print to stdout)
  -o,  --output    <file>  Output file to save changes (single input only)
  -i,  --in-place          Edit input file(s) directly
  -b,  --backup            Create a .bak backup of target file(s) if they exist
  -n,  --dry-run           Preview output without modifying any file
       --trim              Remove leading and trailing whitespace on each line
       --skip-empty        Leave empty lines untouched
       --                  End of options (treat remaining args as filenames)
`)
}
