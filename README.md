# wddx-tools

Command-line and Total Commander tools for reading, previewing, and converting
WDDX packet files on Windows.

WDDX (Web Distributed Data eXchange) is an XML data-interchange format Allaire
introduced in 1998 for ColdFusion. Nobody starts new projects with it, but it
still turns up: serialized data in old ColdFusion and Lucee apps, archived
exports, `<cfwddx>` output saved to disk years ago. When you find one of those
files today, there is not much that will open it and show you what is inside.
These tools do that, and convert it to something current.

There are three programs:

| Program | What it does |
|---|---|
| `wddx.exe` | Inspect a packet, batch-convert to other formats, or open a preview in your browser |
| `json2wddx.exe` | Turn JSON (from a file or stdin) back into a WDDX 1.0 packet |
| `wddxtab.wlx64` | A Total Commander lister plugin: press F3 on a `.wddx` file and read it as a grid or tree |

## Download

Grab the latest release from the [Releases page](https://github.com/JamoCA/wddx-tools/releases):

- `wddx.exe` and `json2wddx.exe` are standalone. No installer, no runtime, no
  dependencies. Drop them somewhere on your PATH and run them.
- `wddxtab.zip` is the Total Commander plugin. See [Total Commander plugin](#total-commander-plugin)
  below for how to install it.

Everything is 64-bit Windows.

## wddx.exe

### info

Shows the packet's WDDX version, its root value type, and every recordset
inside it, with the dot-path you would pass to `--query`, plus row and column
counts.

```
wddx.exe info report.wddx
```

Add `--json` for machine-readable output instead of the human summary (the flag
works before or after the filename):

```
wddx.exe info report.wddx --json
```

You get `{ "file", "version", "root", one of "rootKeys"/"rootLen"/"rootRows"+"rootCols"
depending on the root type, "queries":[{"path","rows","cols"}] }`. A parse error
gives you `{ "error": "..." }` and exit code 1.

### convert

Converts one or more WDDX files to another format.

```
wddx.exe convert report.wddx --format csv
wddx.exe convert report.wddx --format json --shape cfquery --out out.json
wddx.exe convert C:\data\*.wddx --format json --out C:\temp --overwrite
wddx.exe convert earthquakes.wddx --format sql --dialect mysql --table quakes
wddx.exe convert report.wddx --format xlsx --query RECORDS.HEADER
```

Arguments can be individual files, glob patterns (`C:\data\*.wddx`), or a
directory (every `*.wddx` in it, non-recursive).

| Flag | Meaning |
|---|---|
| `--format` | `csv`, `tsv`, `psv`, `ssv`, `json`, `js`, `sql`, `html`, `md`, `xlsx`. Every format except `json`/`js` needs a query (a root recordset or one named with `--query`); `json`/`js` accept any root value |
| `--query` | Dot-path to a nested recordset (for example `RECORDS.HEADER`). Without it, the root recordset is used if there is one; if nothing lives at that path, the error lists the query paths the packet actually has |
| `--shape` | JSON row shape for `--format json`/`js`: `objects` (default, one object per row) or `cfquery` (`{"COLUMNS":[...],"DATA":[[...]]}`) |
| `--var` | Variable name for `--format js` (default `data`); output is `var <name> = <json>;` |
| `--dialect` | SQL dialect for `--format sql`: `mssql` (default), `mysql`, `ansi`. Controls identifier quoting (`[x]` / `` `x` `` / `"x"`) and string escaping |
| `--table` | SQL table name for `--format sql` (default: the source filename without its extension) |
| `--out` | Output file (single input) or an existing directory (multiple inputs). Without it, output is written next to the source file with the format's extension |
| `--bom` | Prepend a UTF-8 BOM to CSV-family output so Excel opens it with the right encoding on a double-click |
| `--overwrite` | Required to replace an existing output file; without it, that file is skipped with a warning |
| `--json` | Emit a JSON result manifest to stdout instead of per-file text: `{ "converted", "failed", "results":[{"in","out","format","rows","status","error"}] }`. Exit code is still 0 if every input converted, 1 if any failed |

Binary columns will not go into a tabular or SQL format (`csv`, `tsv`, `psv`,
`ssv`, `sql`, `html`, `md`, `xlsx`); `convert` reports an error for that column
rather than write garbage. Use `json` or `js` to get binary data out, encoded
as base64, since JSON has no binary type.

Exit code is 0 when every input converted and 1 if any failed. A batch run keeps
going past a failed file and prints a one-line summary at the end.

### preview

```
wddx.exe preview report.wddx
```

This writes a self-contained HTML file to your temp directory, prints its path,
opens it in your default browser, and exits. There is no server running in the
background and nothing to shut down.

A root recordset shows as a sortable, filterable grid. A root struct or array
shows as a collapsible tree, with any recordsets nested inside it rendered in
place. Each grid keeps its header pinned while you scroll (both directions),
numbers the rows down the left edge, and has a filter box that hides the rows
that do not match what you type.

Every text export (CSV, TSV, PSV, SSV, JSON in both shapes, JS, SQL in all three
dialects, HTML, Markdown) is a download button. The file you get is byte-for-byte
what `wddx convert` would have produced, because it runs the same code. XLSX is
built in the browser by an embedded copy of SheetJS Community Edition. It is a
valid `.xlsx` with the same typed cells, just not byte-identical to the excelize
output that `convert --format xlsx` writes.

## json2wddx.exe

Reads JSON from a file argument or from stdin and writes a WDDX 1.0 packet to
stdout or to `--out`.

```
json2wddx.exe data.json --out data.wddx
type data.json | json2wddx.exe
echo {"COLUMNS":["A"],"DATA":[[1]]} | json2wddx.exe
```

The mapping is what you would expect: object to WDDX struct, array to array,
string to string, number to number, `true`/`false` to boolean, `null` to
`<null/>`.

If the JSON is already in the cfquery shape (`{"COLUMNS":[...],"DATA":[[...]]}`),
you get a `<recordset>`. The `--recordset` flag also turns a plain JSON array of
uniform flat objects (same keys in every element, nothing nested) into a
`<recordset>`; without the flag, that array becomes an array of structs instead.

```
json2wddx.exe rows.json --recordset --out rows.wddx
```

## Total Commander plugin

`wddxtab.wlx64` is a lister plugin. Once installed, press F3 on a `.wddx` file
(or use the quick-view panel with Ctrl+Q) and Total Commander opens it with the
plugin.

### Install

The easiest way: open `wddxtab.zip` inside Total Commander itself. TC recognizes
the plugin, asks if you want to install it, and puts it in your plugins folder.
That is the same one-step install the CSVView and other WLX plugins use.

If you would rather do it by hand:

1. Unzip `wddxtab.zip` and copy `wddxtab.wlx64` and `wddxtab.ini` into a folder,
   for example `...\totalcmd\plugins\wlx\wddxtab\`.
2. In Total Commander go to Configuration > Options > Plugins > Lister plugins
   (WLX) > Configure > Add, and point it at `wddxtab.wlx64`.
3. Press F3 on a `.wddx` file to confirm it loads.

### Using it

- A packet that is just a query opens as a grid. Click a column header to sort.
  There is a row-number column down the left; it renumbers to match whatever you
  are looking at after a sort or filter.
- A packet with structs and arrays opens as a tree. Double-click a query node to
  open it as a grid, and press Backspace to go back to the tree.
- Ctrl+C copies the selected rows (the data columns, not the row number).
- F7 is Total Commander's search. In the grid it filters: type some text and the
  rows that do not contain it disappear; clear it to bring them back. In the tree
  it jumps to the next match, the way TC's search normally works.
- Right-click for the export menu. A query can go out as any of the supported
  formats, including SQL (pick the dialect) and JSON (pick the shape). The whole
  packet can go out as JSON.

### wddxtab.ini

Settings live next to the plugin in `wddxtab.ini`, under a `[wddxtab]` section:

```ini
[wddxtab]
detect-string=EXT="WDDX" | ([0]="<" & FIND("<wddxPacket"))
max-file-size=104857600
dialect=mssql
shape=objects
```

| Key | Meaning | Default |
|---|---|---|
| `detect-string` | The Total Commander detect-string that decides which files this plugin claims | `EXT="WDDX" \| ([0]="<" & FIND("<wddxPacket"))` |
| `max-file-size` | Largest file (in bytes) the plugin will try to load; anything bigger is declined so TC falls through to the next viewer | `104857600` (100 MB) |
| `dialect` | Default SQL dialect for the export menu (`mssql`, `mysql`, or `ansi`); updated when you pick a different one from the menu | `mssql` |
| `shape` | Default JSON row shape for the export menu (`objects` or `cfquery`); updated when you pick a different one from the menu | `objects` |

By default the plugin claims files with a `.wddx` extension, or any file that
starts with `<wddxPacket` so a packet saved as `.xml` or `.txt` still gets
picked up. If `wddxtab.ini` is missing, or a key is not set, the defaults above
apply.

## Known limits

- Binary columns will not export to CSV, TSV, PSV, SSV, SQL, HTML, Markdown, or
  XLSX. Use JSON or JS to get binary data out as base64.
- The preview's XLSX download is built by SheetJS in the browser, so it is not
  byte-identical to `wddx convert --format xlsx` (which uses excelize on the Go
  side). Both are valid `.xlsx` with the same typed cells. Every other preview
  download does match the CLI byte for byte.
- The plugin ships as a 64-bit lister plugin only. There is no 32-bit `.wlx`,
  since current Total Commander installs are almost all 64-bit.
- The plugin grid has no status bar yet (row and column counts, current cell).
- The preview leaves its HTML file in `%TEMP%` on purpose, since the browser
  needs it after the tool has already exited. Those files do not clean
  themselves up, so `%TEMP%` collects `wddx-preview-*.html` over time.
- A previewed query carries its data more than once in the page (the interactive
  grid plus one prepared download per text format), so the HTML runs several
  times the size of the source data. A very large recordset makes a large file.
- `json2wddx` reads one JSON value and stops. Trailing bytes after that first
  value are ignored rather than treated as an error.

## License

wddx-tools is released under the MIT License. See [LICENSE](LICENSE).

The preview embeds SheetJS Community Edition (`xlsx.full.min.js`) to build XLSX
files in the browser. SheetJS CE is a separate project, licensed under the
Apache License 2.0. See [internal/render/vendor/README.md](internal/render/vendor/README.md)
for the exact version and source.
