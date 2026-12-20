package processor

import (
	"bufio"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
)

type ReplacePair struct {
	Select  string
	Replace string
}

type Config struct {
	AddFirst    string
	AddEnd      string
	Template    string
	CaseMode    string // "upper", "lower", or ""
	Dedup       bool
	IgnoreCase  bool
	UseRegex    bool
	Trim        bool
	SkipEmpty   bool
	KeepFilters []string
	DropFilters []string
	Replaces    []ReplacePair
	OnDebug     func(string)
}

type Stats struct {
	Lines    int
	Modified int
	Dropped  int
}

func (s Stats) Summary() string {
	msg := fmt.Sprintf("%d/%d lines modified", s.Modified, s.Lines)
	if s.Dropped > 0 {
		msg += fmt.Sprintf(", %d dropped", s.Dropped)
	}
	return msg
}

func replaceAllFold(s, old, new string) string {
	if old == "" {
		return s
	}
	lowerS := strings.ToLower(s)
	lowerOld := strings.ToLower(old)
	var b strings.Builder
	i := 0
	for {
		idx := strings.Index(lowerS[i:], lowerOld)
		if idx == -1 {
			b.WriteString(s[i:])
			break
		}
		b.WriteString(s[i : i+idx])
		b.WriteString(new)
		i += idx + len(lowerOld)
	}
	return b.String()
}

func containsMatch(line, substr string, ignoreCase bool) bool {
	if ignoreCase {
		return strings.Contains(strings.ToLower(line), strings.ToLower(substr))
	}
	return strings.Contains(line, substr)
}

func compileRegex(pattern string, ignoreCase bool) (*regexp.Regexp, error) {
	if ignoreCase {
		pattern = "(?i)" + pattern
	}
	return regexp.Compile(pattern)
}

func Process(r io.Reader, w io.Writer, cfg Config) (Stats, error) {
	var stats Stats
	seen := make(map[string]struct{})
	outNum := 0

	var keepRe, dropRe, replaceRe []*regexp.Regexp
	if cfg.UseRegex {
		for _, kf := range cfg.KeepFilters {
			re, err := compileRegex(kf, cfg.IgnoreCase)
			if err != nil {
				return stats, fmt.Errorf("invalid --keep regex %q: %w", kf, err)
			}
			keepRe = append(keepRe, re)
		}
		for _, df := range cfg.DropFilters {
			re, err := compileRegex(df, cfg.IgnoreCase)
			if err != nil {
				return stats, fmt.Errorf("invalid --drop regex %q: %w", df, err)
			}
			dropRe = append(dropRe, re)
		}
		for _, pair := range cfg.Replaces {
			re, err := compileRegex(pair.Select, cfg.IgnoreCase)
			if err != nil {
				return stats, fmt.Errorf("invalid -s regex %q: %w", pair.Select, err)
			}
			replaceRe = append(replaceRe, re)
		}
	}

	scanner := bufio.NewScanner(r)
	buf := make([]byte, 64*1024)
	scanner.Buffer(buf, 10*1024*1024)

	bw := bufio.NewWriter(w)
	defer bw.Flush()

	dbg := func(msg string) {
		if cfg.OnDebug != nil {
			cfg.OnDebug(msg)
		}
	}

	for scanner.Scan() {
		line := scanner.Text()
		stats.Lines++
		origLine := line

		if cfg.Trim {
			line = strings.TrimSpace(line)
		}

		if cfg.SkipEmpty && line == "" {
			if _, err := bw.WriteString("\n"); err != nil {
				return stats, err
			}
			continue
		}

		if len(cfg.KeepFilters) > 0 {
			kept := false
			if cfg.UseRegex {
				for _, re := range keepRe {
					if re.MatchString(line) {
						kept = true
						break
					}
				}
			} else {
				for _, kf := range cfg.KeepFilters {
					if containsMatch(line, kf, cfg.IgnoreCase) {
						kept = true
						break
					}
				}
			}
			if !kept {
				stats.Dropped++
				dbg(fmt.Sprintf("L%d: [dropped by --keep]", stats.Lines))
				continue
			}
		}

		if len(cfg.DropFilters) > 0 {
			dropped := false
			if cfg.UseRegex {
				for _, re := range dropRe {
					if re.MatchString(line) {
						dropped = true
						break
					}
				}
			} else {
				for _, df := range cfg.DropFilters {
					if containsMatch(line, df, cfg.IgnoreCase) {
						dropped = true
						break
					}
				}
			}
			if dropped {
				stats.Dropped++
				dbg(fmt.Sprintf("L%d: [dropped by --drop]", stats.Lines))
				continue
			}
		}

		if cfg.Dedup {
			key := line
			if cfg.IgnoreCase {
				key = strings.ToLower(line)
			}
			if _, exists := seen[key]; exists {
				stats.Dropped++
				dbg(fmt.Sprintf("L%d: [duplicate removed]", stats.Lines))
				continue
			}
			seen[key] = struct{}{}
		}

		outNum++

		switch cfg.CaseMode {
		case "upper":
			line = strings.ToUpper(line)
		case "lower":
			line = strings.ToLower(line)
		}

		for idx, pair := range cfg.Replaces {
			if cfg.UseRegex {
				line = replaceRe[idx].ReplaceAllString(line, pair.Replace)
			} else if cfg.IgnoreCase {
				line = replaceAllFold(line, pair.Select, pair.Replace)
			} else {
				line = strings.ReplaceAll(line, pair.Select, pair.Replace)
			}
		}

		if cfg.AddFirst != "" {
			line = cfg.AddFirst + line
		}
		if cfg.AddEnd != "" {
			line = line + cfg.AddEnd
		}

		if cfg.Template != "" {
			rendered := strings.ReplaceAll(cfg.Template, "{n}", strconv.Itoa(outNum))
			rendered = strings.ReplaceAll(rendered, "{line}", line)
			line = rendered
		}

		if line != origLine {
			stats.Modified++
			dbg(fmt.Sprintf("L%d: '%s' -> '%s'", stats.Lines, origLine, line))
		}

		if _, err := bw.WriteString(line + "\n"); err != nil {
			return stats, err
		}
	}

	if err := scanner.Err(); err != nil {
		return stats, err
	}
	return stats, bw.Flush()
}
