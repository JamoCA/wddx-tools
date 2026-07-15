// wddx previews, inspects and converts WDDX packet files.
//
// Usage:
//   wddx info <file>
//   wddx convert <files...> --format <fmt> [flags]
//   wddx preview <file>
package main

import (
	"fmt"
	"os"
)

func usage() {
	fmt.Fprintln(os.Stderr, `usage:
  wddx info <file>                 show packet structure and query paths
  wddx convert <files...> [flags]  convert to csv/tsv/psv/ssv/json/js/sql/html/md/xlsx
  wddx preview <file>              open a browser preview`)
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "info":
		os.Exit(runInfo(os.Args[2:], os.Stdout))
	case "convert":
		os.Exit(runConvert(os.Args[2:], os.Stdout))
	case "preview":
		os.Exit(runPreview(os.Args[2:]))
	default:
		usage()
		os.Exit(2)
	}
}
