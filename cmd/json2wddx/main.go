// json2wddx converts a JSON document to a WDDX 1.0 packet.
//
// Usage: json2wddx [file.json] [--out file.wddx] [--recordset]
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"wddx-tools/internal/wddxout"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("json2wddx", flag.ContinueOnError)
	fs.SetOutput(stderr)
	out := fs.String("out", "", "output file (default stdout)")
	asRecordset := fs.Bool("recordset", false, "convert a JSON array of flat objects to a WDDX recordset")

	flagArgs, positional := splitArgs(args)
	if err := fs.Parse(flagArgs); err != nil {
		return 2
	}
	if len(positional) > 1 {
		fmt.Fprintln(stderr, "json2wddx: expected at most one input file")
		return 2
	}

	in := stdin
	if len(positional) == 1 {
		f, err := os.Open(positional[0])
		if err != nil {
			fmt.Fprintln(stderr, "json2wddx:", err)
			return 1
		}
		defer f.Close()
		in = f
	}

	dec := json.NewDecoder(in)
	dec.UseNumber()
	v, err := decodeJSON(dec)
	if err != nil {
		fmt.Fprintln(stderr, "json2wddx:", fmt.Errorf("invalid JSON: %w", err))
		return 1
	}

	if rs, ok := detectCFQuery(v); ok {
		v = rs
	} else if *asRecordset {
		rs, err := arrayToRecordset(v)
		if err != nil {
			fmt.Fprintln(stderr, "json2wddx:", err)
			return 1
		}
		v = rs
	}

	packet, err := wddxout.Serialize(v)
	if err != nil {
		fmt.Fprintln(stderr, "json2wddx:", err)
		return 1
	}
	if *out == "" {
		fmt.Fprintln(stdout, packet)
		return 0
	}
	if err := os.WriteFile(*out, []byte(packet), 0644); err != nil {
		fmt.Fprintln(stderr, "json2wddx:", err)
		return 1
	}
	return 0
}

// splitArgs separates flag tokens from positional arguments so flags may
// appear before or after the input file. "--out" consumes the next token
// as its value unless given as --out=value.
func splitArgs(args []string) (flagArgs, positional []string) {
	for i := 0; i < len(args); i++ {
		a := args[i]
		if !strings.HasPrefix(a, "-") {
			positional = append(positional, a)
			continue
		}
		flagArgs = append(flagArgs, a)
		name := strings.TrimLeft(a, "-")
		if (name == "out") && i+1 < len(args) {
			i++
			flagArgs = append(flagArgs, args[i])
		}
	}
	return
}
