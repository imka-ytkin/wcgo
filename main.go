package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

const defaultTop = 10

const usageText = `Usage: wcgo [options] FILE

Options:
  --top N          print at most N rows (default 10)
  --min-length N   ignore words shorter than N characters
  -h, --help       show this message
`

type options struct {
	path      string
	top       int
	minLength int
	help      bool
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	opts, err := parseArgs(args)
	if err != nil {
		fmt.Fprintf(stderr, "wcgo: %v\n", err)
		return 2
	}
	if opts.help {
		fmt.Fprint(stdout, usageText)
		return 0
	}
	file, err := os.Open(opts.path)
	if err != nil {
		fmt.Fprintf(stderr, "wcgo: %v\n", err)
		return 1
	}
	defer file.Close()
	counts, err := CountWords(file, opts.minLength)
	if err != nil {
		fmt.Fprintf(stderr, "wcgo: %v\n", err)
		return 1
	}
	for _, item := range TopWords(counts, opts.top) {
		fmt.Fprintf(stdout, "%d\t%s\n", item.Count, item.Word)
	}
	return 0
}

func parseArgs(args []string) (options, error) {
	opts := options{top: defaultTop}
	var file string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-h" || arg == "--help":
			opts.help = true
		case arg == "--top" || arg == "--min-length":
			if i+1 >= len(args) {
				return opts, fmt.Errorf("%s needs a value", arg)
			}
			i++
			if err := setOption(&opts, arg, args[i]); err != nil {
				return opts, err
			}
		case strings.HasPrefix(arg, "--top="):
			if err := setOption(&opts, "--top", strings.TrimPrefix(arg, "--top=")); err != nil {
				return opts, err
			}
		case strings.HasPrefix(arg, "--min-length="):
			if err := setOption(&opts, "--min-length", strings.TrimPrefix(arg, "--min-length=")); err != nil {
				return opts, err
			}
		case strings.HasPrefix(arg, "-"):
			return opts, fmt.Errorf("unknown option %q", arg)
		default:
			if file != "" {
				return opts, fmt.Errorf("expected one input file")
			}
			file = arg
		}
	}
	if opts.help {
		return opts, nil
	}
	if file == "" {
		return opts, fmt.Errorf("missing input file")
	}
	opts.path = file
	if opts.top < 1 {
		return opts, fmt.Errorf("--top must be at least 1")
	}
	if opts.minLength < 0 {
		return opts, fmt.Errorf("--min-length must not be negative")
	}
	return opts, nil
}

func setOption(opts *options, name, raw string) error {
	value, err := strconv.Atoi(raw)
	if err != nil {
		return fmt.Errorf("%s expects an integer", name)
	}
	switch name {
	case "--top":
		opts.top = value
	case "--min-length":
		opts.minLength = value
	default:
		return fmt.Errorf("unknown option %q", name)
	}
	return nil
}
