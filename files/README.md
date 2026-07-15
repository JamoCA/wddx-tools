# Sample WDDX fixtures

These files are used by the tests and as example data. They contain no private
or proprietary data. If you want to swap any of them out, regenerate from a CSV
(see below) and update the row/column counts the tests assert.

## earthquakes.wddx

A 500-row recordset (22 columns) with dateTime, number, string, and null cells.

- Source: USGS earthquake feed, magnitude 2.5+, past 30 days.
  https://earthquake.usgs.gov/earthquakes/feed/v1.0/summary/2.5_month.csv
- License: public domain. USGS data produced by the U.S. Geological Survey (a
  U.S. federal agency) is not subject to copyright. See
  https://www.usgs.gov/information-policies-and-instructions/copyrights-and-credits
- How it was built: the first 500 rows of the feed were converted to a WDDX 1.0
  recordset. The `time` and `updated` columns became `<dateTime>`, numeric
  columns became `<number>`, empty cells became `<null/>`, and place names were
  folded to ASCII.

The USGS feed is regenerated continuously, so re-downloading it produces
different earthquakes. The committed copy is a fixed snapshot.

## iris.wddx

A 9-row recordset (5 columns): four numeric measurements plus a species string.

- Source: Fisher's Iris flower data set (1936), a standard public example
  dataset. Fetched from the seaborn-data collection:
  https://raw.githubusercontent.com/mwaskom/seaborn-data/master/iris.csv
- The first 9 rows were converted to a WDDX 1.0 recordset.

## LargeWddxSample.wddx

A pretty-printed WDDX packet with a struct root and nested recordsets, used to
test tree parsing and nested-query lookup. It shipped with the project as a
found sample.

## Regenerating from a CSV

Any CSV with a header row can be turned into a WDDX recordset. The tests expect
specific row and column counts, so if you replace a file, update the matching
assertions (search the test files for the old counts).
