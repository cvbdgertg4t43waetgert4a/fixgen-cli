package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "fixgen:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	ordered, err := reorder(args)
	if err != nil {
		return err
	}
	fs := flag.NewFlagSet("fixgen", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	count := fs.Int("count", 1, "number of records")
	seed := fs.Int64("seed", 1, "deterministic seed")
	if err := fs.Parse(ordered); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("usage: fixgen schema.json --count 20 --seed 9")
	}
	schema, err := LoadSchema(fs.Arg(0))
	if err != nil {
		return err
	}
	records, err := NewGenerator(*seed).Records(schema, *count)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	return enc.Encode(records)
}

func reorder(args []string) ([]string, error) {
	var flags, positional []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if strings.HasPrefix(arg, "-") {
			flags = append(flags, arg)
			if !strings.Contains(arg, "=") && (arg == "--count" || arg == "-count" || arg == "--seed" || arg == "-seed") {
				i++
				if i >= len(args) {
					return nil, fmt.Errorf("%s needs a value", arg)
				}
				flags = append(flags, args[i])
			}
			continue
		}
		positional = append(positional, arg)
	}
	if len(positional) > 1 {
		return nil, fmt.Errorf("unexpected argument %q", positional[1])
	}
	return append(flags, positional...), nil
}
