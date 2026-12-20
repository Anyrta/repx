package cli

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/Anyrta/repx/v2/internal/fileutil"
	"github.com/Anyrta/repx/v2/internal/processor"
)

func Run(args []string) int {
	var log Logger
	if len(args) == 0 {
		log.Help()
		return 1
	}

	var cfg processor.Config
	var inputFiles, selects, replaces []string
	var outputFile, appendFile string
	inPlace, backupMode, dryRun := false, false, false

	for _, a := range args {
		if a == "--" {
			break
		}
		if a == "-q" || a == "--quiet" || a == "-silent" || a == "--silent" {
			log.Quiet = true
		}
	}

	endOfOptions := false
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if endOfOptions {
			inputFiles = append(inputFiles, arg)
			continue
		}

		needArg := func() (string, bool) {
			if i+1 >= len(args) {
				log.Err(fmt.Sprintf("Option %s requires an argument", arg))
				return "", false
			}
			i++
			return args[i], true
		}

		switch arg {
		case "--":
			endOfOptions = true
		case "-af", "--add-first":
			v, ok := needArg()
			if !ok {
				return 1
			}
			cfg.AddFirst = v
		case "-ae", "--add-end":
			v, ok := needArg()
			if !ok {
				return 1
			}
			cfg.AddEnd = v
		case "-s", "--select":
			v, ok := needArg()
			if !ok {
				return 1
			}
			selects = append(selects, v)
		case "-r", "--replace":
			v, ok := needArg()
			if !ok {
				return 1
			}
			replaces = append(replaces, v)
		case "-t", "--template":
			v, ok := needArg()
			if !ok {
				return 1
			}
			cfg.Template = v
		case "--keep":
			v, ok := needArg()
			if !ok {
				return 1
			}
			cfg.KeepFilters = append(cfg.KeepFilters, v)
		case "--drop":
			v, ok := needArg()
			if !ok {
				return 1
			}
			cfg.DropFilters = append(cfg.DropFilters, v)
		case "--dedup":
			cfg.Dedup = true
		case "--upper":
			cfg.CaseMode = "upper"
		case "--lower":
			cfg.CaseMode = "lower"
		case "-I", "--ignore-case":
			cfg.IgnoreCase = true
		case "-E", "--regexp":
			cfg.UseRegex = true
		case "-a", "--append":
			v, ok := needArg()
			if !ok {
				return 1
			}
			appendFile = v
		case "-o", "--output":
			v, ok := needArg()
			if !ok {
				return 1
			}
			outputFile = v
		case "-i", "--in-place":
			inPlace = true
		case "-b", "--backup":
			backupMode = true
		case "-n", "--dry-run":
			dryRun = true
		case "--trim":
			cfg.Trim = true
		case "--skip-empty":
			cfg.SkipEmpty = true
		case "-q", "--quiet", "-silent", "--silent":
			log.Quiet = true
		case "-v", "--verbose":
			log.Verbose = true
		case "-V", "--version":
			fmt.Printf("repx v%s\n", Version)
			return 0
		case "-h", "--help":
			log.Help()
			return 0
		default:
			if strings.HasPrefix(arg, "-") {
				log.Err(fmt.Sprintf("Unknown option: %s", arg))
				return 1
			}
			inputFiles = append(inputFiles, arg)
		}
	}

	if len(selects) != len(replaces) {
		log.Err("Each -s (--select) must have a corresponding -r (--replace)")
		return 1
	}
	for i := range selects {
		if selects[i] == "" {
			log.Err("Selected text (-s) must not be empty")
			return 1
		}
		cfg.Replaces = append(cfg.Replaces, processor.ReplacePair{Select: selects[i], Replace: replaces[i]})
	}

	for _, f := range inputFiles {
		info, err := os.Stat(f)
		if err != nil || info.IsDir() {
			log.Err(fmt.Sprintf("Input file not found: %s", f))
			return 1
		}
	}

	if inPlace {
		if len(inputFiles) == 0 {
			log.Err("-i/--in-place requires at least one input file")
			return 1
		}
		if outputFile != "" {
			log.Err("Cannot use -i/--in-place and -o/--output together")
			return 1
		}
	}
	if appendFile != "" {
		if inPlace || outputFile != "" {
			log.Err("Cannot use -a/--append with -i/--in-place or -o/--output")
			return 1
		}
	}
	if outputFile != "" && len(inputFiles) > 1 {
		log.Err("Cannot use -o/--output with multiple input files (use -i/--in-place instead)")
		return 1
	}

	cfg.OnDebug = log.Dbg

	if stat, err := os.Stdout.Stat(); err == nil && (stat.Mode()&os.ModeCharDevice) != 0 {
		log.Banner()
	}

	if dryRun {
		return runStream(log, inputFiles, cfg, true)
	}
	if appendFile != "" {
		return runAppend(log, inputFiles, appendFile, cfg)
	}
	if inPlace {
		return runInPlace(log, inputFiles, cfg, backupMode)
	}
	if outputFile != "" {
		return runOutputFile(log, inputFiles, outputFile, cfg, backupMode)
	}
	return runStream(log, inputFiles, cfg, false)
}

func runStream(log Logger, inputFiles []string, cfg processor.Config, dryRun bool) int {
	if dryRun {
		log.Wrn("Dry-run mode enabled (no files will be modified)")
	}
	var total processor.Stats
	if len(inputFiles) > 0 {
		for _, f := range inputFiles {
			if dryRun {
				log.Inf("Previewing " + f)
			} else {
				log.Inf("Reading input from " + f)
			}
			file, err := os.Open(f)
			if err != nil {
				log.Err(err.Error())
				return 1
			}
			st, err := processor.Process(file, os.Stdout, cfg)
			file.Close()
			if err != nil {
				log.Err(err.Error())
				return 1
			}
			total.Lines += st.Lines
			total.Modified += st.Modified
			total.Dropped += st.Dropped
		}
	} else {
		log.Inf("Reading input from stdin")
		st, err := processor.Process(os.Stdin, os.Stdout, cfg)
		if err != nil {
			log.Err(err.Error())
			return 1
		}
		total = st
	}
	if dryRun {
		log.Inf("Preview finished: " + total.Summary())
	} else {
		log.Ok("Finished: " + total.Summary())
	}
	return 0
}

func runInPlace(log Logger, inputFiles []string, cfg processor.Config, backupMode bool) int {
	for _, f := range inputFiles {
		log.Inf("Processing " + f)
		in, err := os.Open(f)
		if err != nil {
			log.Err(err.Error())
			return 1
		}
		tmpFile, err := fileutil.CreateTemp(f)
		if err != nil {
			in.Close()
			log.Err("Failed to create temporary file: " + err.Error())
			return 1
		}
		tmpName := tmpFile.Name()

		st, err := processor.Process(in, tmpFile, cfg)
		in.Close()
		tmpFile.Close()
		if err != nil {
			os.Remove(tmpName)
			log.Err(err.Error())
			return 1
		}
		if backupMode {
			if err := fileutil.Copy(f, f+".bak"); err != nil {
				os.Remove(tmpName)
				log.Err("Backup failed: " + err.Error())
				return 1
			}
			log.Inf("Backup created: " + f + ".bak")
		}
		if err := os.Rename(tmpName, f); err != nil {
			os.Remove(tmpName)
			log.Err(err.Error())
			return 1
		}
		log.Ok(fmt.Sprintf("Saved to %s (%s)", f, st.Summary()))
	}
	return 0
}

func runOutputFile(log Logger, inputFiles []string, outputFile string, cfg processor.Config, backupMode bool) int {
	var r io.Reader = os.Stdin
	if len(inputFiles) == 1 {
		log.Inf("Reading input from " + inputFiles[0])
		inFile, err := os.Open(inputFiles[0])
		if err != nil {
			log.Err(err.Error())
			return 1
		}
		defer inFile.Close()
		r = inFile
	} else {
		log.Inf("Reading input from stdin")
	}

	tmpFile, err := fileutil.CreateTemp(outputFile)
	if err != nil {
		log.Err("Failed to create temporary file: " + err.Error())
		return 1
	}
	tmpName := tmpFile.Name()

	st, err := processor.Process(r, tmpFile, cfg)
	tmpFile.Close()
	if err != nil {
		os.Remove(tmpName)
		log.Err(err.Error())
		return 1
	}
	if backupMode {
		if _, err := os.Stat(outputFile); err == nil {
			if err := fileutil.Copy(outputFile, outputFile+".bak"); err != nil {
				os.Remove(tmpName)
				log.Err("Backup failed: " + err.Error())
				return 1
			}
			log.Inf("Backup created: " + outputFile + ".bak")
		}
	}
	if err := os.Rename(tmpName, outputFile); err != nil {
		os.Remove(tmpName)
		log.Err(err.Error())
		return 1
	}
	log.Ok(fmt.Sprintf("Saved to %s (%s)", outputFile, st.Summary()))
	return 0
}

func runAppend(log Logger, inputFiles []string, targetFile string, cfg processor.Config) int {
	existing := make(map[string]struct{})
	if f, err := os.Open(targetFile); err == nil {
		sc := bufio.NewScanner(f)
		buf := make([]byte, 64*1024)
		sc.Buffer(buf, 10*1024*1024)
		for sc.Scan() {
			key := sc.Text()
			if cfg.IgnoreCase {
				key = strings.ToLower(key)
			}
			existing[key] = struct{}{}
		}
		f.Close()
	}

	out, err := os.OpenFile(targetFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		log.Err("Failed to open append target: " + err.Error())
		return 1
	}
	defer out.Close()

	var readers []io.Reader
	if len(inputFiles) > 0 {
		for _, f := range inputFiles {
			file, err := os.Open(f)
			if err != nil {
				log.Err(err.Error())
				return 1
			}
			defer file.Close()
			readers = append(readers, file)
		}
	} else {
		readers = append(readers, os.Stdin)
	}

	var buf bytes.Buffer
	for _, r := range readers {
		if _, err := processor.Process(r, &buf, cfg); err != nil {
			log.Err(err.Error())
			return 1
		}
	}

	added := 0
	sc := bufio.NewScanner(&buf)
	for sc.Scan() {
		line := sc.Text()
		key := line
		if cfg.IgnoreCase {
			key = strings.ToLower(line)
		}
		if _, exists := existing[key]; exists {
			continue
		}
		existing[key] = struct{}{}
		if _, err := out.WriteString(line + "\n"); err != nil {
			log.Err(err.Error())
			return 1
		}
		fmt.Println(line)
		added++
	}

	log.Ok(fmt.Sprintf("Appended %d new line(s) to %s", added, targetFile))
	return 0
}
