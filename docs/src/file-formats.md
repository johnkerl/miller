<!--  PLEASE DO NOT EDIT DIRECTLY. EDIT THE .md.in FILE PLEASE. -->
<div>
<span class="quicklinks">
Quick links:
&nbsp;
<a class="quicklink" href="../reference-main-flag-list/index.html">Flags</a>
&nbsp;
<a class="quicklink" href="../reference-verbs/index.html">Verbs</a>
&nbsp;
<a class="quicklink" href="../reference-dsl-builtin-functions/index.html">Functions</a>
&nbsp;
<a class="quicklink" href="../glossary/index.html">Glossary</a>
&nbsp;
<a class="quicklink" href="../release-docs/index.html">Release docs</a>
</span>
</div>
# File formats

Miller handles name-indexed data using several formats: some you probably know
by name, such as CSV, TSV, JSON, JSON Lines, YAML, and DCF -- and other formats you're likely already
seeing and using in your structured data.

Additionally, Miller gives you the option to include comments within your data.

## Examples

<pre class="pre-highlight-in-pair">
<b>mlr help file-formats</b>
</pre>
<pre class="pre-non-highlight-in-pair">
CSV/CSV-lite: comma-separated values with separate header line
TSV: same but with tabs in places of commas
+---------------------+
| apple,bat,cog       |
| 1,2,3               | Record 1: "apple":"1", "bat":"2", "cog":"3"
| 4,5,6               | Record 2: "apple":"4", "bat":"5", "cog":"6"
+---------------------+

JSON (array of objects):
+---------------------+
| [                   |
| {                   |
|  "apple": 1,        | Record 1: "apple":"1", "bat":"2", "cog":"3"
|  "bat": 2,          |
|  "cog": 3           |
| },                  |
| {                   |
|   "dish": {         | Record 2: "dish.egg":"7",
|     "egg": 7,       | "dish.flint":"8", "garlic":""
|     "flint": 8      |
|   },                |
|   "garlic": ""      |
| }                   |
| ]                   |
+---------------------+

JSON Lines (sequence of one-line objects):
+------------------------------------------------+
| {"apple": 1, "bat": 2, "cog": 3}               |
| {"dish": {"egg": 7, "flint": 8}, "garlic": ""} |
+------------------------------------------------+
  Record 1: "apple":"1", "bat":"2", "cog":"3"
  Record 2: "dish:egg":"7", "dish:flint":"8", "garlic":""

YAML (single document = object or array of objects; multiple documents with ---):
+---------------------+
| apple: 1            |
| bat: 2              | Record 1: "apple":"1", "bat":"2", "cog":"3"
| cog: 3              |
| ---                 |
| dish: 7             | Record 2: "dish":"7", "egg":"8"
| egg: 8              |
+---------------------+

PPRINT: pretty-printed tabular
+---------------------+
| apple bat cog       |
| 1     2   3         | Record 1: "apple:"1", "bat":"2", "cog":"3"
| 4     5   6         | Record 2: "apple":"4", "bat":"5", "cog":"6"
+---------------------+

Markdown tabular:
+-----------------------+
| | apple | bat | cog | |
| | ---   | --- | --- | |
| | 1     | 2   | 3   | | Record 1: "apple:"1", "bat":"2", "cog":"3"
| | 4     | 5   | 6   | | Record 2: "apple":"4", "bat":"5", "cog":"6"
+-----------------------+

XTAB: pretty-printed transposed tabular
+---------------------+
| apple 1             | Record 1: "apple":"1", "bat":"2", "cog":"3"
| bat   2             |
| cog   3             |
|                     |
| dish 7              | Record 2: "dish":"7", "egg":"8"
| egg  8              |
+---------------------+

DKVP: delimited key-value pairs (Miller default format)
+---------------------+
| apple=1,bat=2,cog=3 | Record 1: "apple":"1", "bat":"2", "cog":"3"
| dish=7,egg=8,flint  | Record 2: "dish":"7", "egg":"8", "3":"flint"
+---------------------+

DKVPX: delimited key-value pairs with CSV-style quoting
+----------------------------------+
| apple=1,bat=2,cog=3              | Record 1: "apple":"1", "bat":"2", "cog":"3"
| "x,y"="a,b,c",z=3                | Record 2: "x,y":"a,b,c", "z":"3"
+----------------------------------+

NIDX: implicitly numerically indexed (Unix-toolkit style)
+---------------------+
| the quick brown     | Record 1: "1":"the", "2":"quick", "3":"brown"
| fox jumped          | Record 2: "1":"fox", "2":"jumped"
+---------------------+

DCF: Debian control file format
+------------+
| apple: 1   |
| bat: 2     |
| cog: 3     |
|            |
| dish: 7    |
| egg: 8     |
| 3: flint   |
+------------+
</pre>

## CSV/TSV/ASV/USV/etc.

When `mlr` is invoked with the `--csv` or `--csvlite` option, key names are found on the first record, and values are taken from subsequent records.  This includes the case of CSV-formatted files.  See [Record Heterogeneity](record-heterogeneity.md) for how Miller handles changes of field names within a single data stream.

Miller has record separator `RS` and field separator `FS`, just as `awk` does. (See also the [separators page](reference-main-separators.md).)

**CSV (comma-separated values):** Miller's `--csv` flag supports [RFC-4180 CSV](https://tools.ietf.org/html/rfc4180).

* Both LF and CRLF line terminators are accepted on input. Output uses LF by default. Use `--ors crlf` for RFC-4180-style CRLF output on any platform (see [Separators](reference-main-separators.md)).
* Any cell containing a comma or a carriage return within it must be double-quoted.

For a concrete round-trip check, download the [three-record CSV with a multiline note](https://spreadsheettoapp.ai/compare/sheetforge-vs-spreadsheet-to-app#csv-round-trip), which includes CRLF inside a quoted field as well as between records. On Miller 6.24.0, `mlr --csv cat csv-notes-multiline.csv` normalizes those CRLFs to LF, whereas `mlr --csv --ors crlf cat csv-notes-multiline.csv` produces byte-identical output for this particular fixture. Compare files with `cmp` when exact bytes matter: CSV parsing and writing in general do not guarantee a byte-for-byte round trip.

**TSV (tab-separated values):** Miller's `--tsv` supports [IANA TSV](https://www.iana.org/assignments/media-types/text/tab-separated-values).

* `FS` is tab and `RS` is newline (or carriage return + linefeed for Windows).
* On input, if fields have `\r`, `\n`, `\t`, or `\\`, those are decoded as carriage return, newline, tab, and backslash, respectively.
* On output, the reverse is done -- for example, if a field has an embedded newline, that newline is replaced by `\n`.
* A tab within a cell must be encoded as `\t`.
* A carriage return within a cell must be encoded as `\n`.

**ASV (ASCII-separated values):** the flags `--asv`, `--iasv`, `--oasv`, `--asvlite`, `--iasvlite`, and `--oasvlite` are analogous except they use ASCII FS and RS `0x1f` and `0x1e`, respectively.

**USV (Unicode-separated values):** likewise, the flags `--usv`, `--iusv`, `--ousv`, `--usvlite`, `--iusvlite`, and `--ousvlite` use Unicode FS and RS `U+241F` (UTF-8 `0x0xe2909f`) and `U+241E` (UTF-8 `0xe2909e`), respectively.

Here are the differences between CSV and CSV-lite:

* CSV-lite naively splits lines on newline, and fields on comma -- embedded commas and newlines are not escaped in any way.

* CSV supports [RFC-4180](https://tools.ietf.org/html/rfc4180)-style double-quoting, including the ability to have commas and/or LF/CRLF line-endings contained within an input field; CSV-lite does not.

* CSV does not allow heterogeneous data; CSV-lite does (see also [Record Heterogeneity](record-heterogeneity.md)).

* TSV-lite is simply CSV-lite with the field separator set to tab instead of a comma.
In particular, no encoding/decoding of  `\r`, `\n`, `\t`, or `\\` is done.

* CSV-lite allows changing FS and/or RS to any values, perhaps multi-character.

* CSV-lite and TSV-lite handle schema changes ("schema" meaning "ordered list of field names in a given record") by adding a newline and re-emitting the header. CSV and TSV, by contrast, do the following:
  * If there are too few keys, but these match the header, empty fields are emitted.
  * If there are too many keys, but these match the header up to the number of header fields, the extra fields are emitted.
  * If keys don't match the header, this is an error.

<pre class="pre-highlight-in-pair">
<b>cat data/under-over.json</b>
</pre>
<pre class="pre-non-highlight-in-pair">
[
  { "a": 1, "b": 2, "c": 3 },
  { "a": 4, "b": 5, "c": 6, "d": 7 },
  { "a": 7, "b": 8 },
  { "a": 9, "b": 10, "c": 11 }
]
</pre>

<pre class="pre-highlight-in-pair">
<b>mlr --ijson --ocsvlite cat data/under-over.json</b>
</pre>
<pre class="pre-non-highlight-in-pair">
a,b,c
1,2,3

a,b,c,d
4,5,6,7

a,b
7,8

a,b,c
9,10,11
</pre>

<pre class="pre-highlight-in-pair">
<b>mlr --ijson --ocsvlite cat data/key-change.json</b>
</pre>
<pre class="pre-non-highlight-in-pair">
a,b,c
1,2,3
4,5,6

a,X,c
7,8,9
</pre>

<pre class="pre-highlight-in-pair">
<b>mlr --ijson --ocsv cat data/under-over.json</b>
</pre>
<pre class="pre-non-highlight-in-pair">
a,b,c
1,2,3
4,5,6,7
7,8,
9,10,11
</pre>

<pre class="pre-highlight-in-pair">
<b>mlr --ijson --ocsv cat data/key-change.json</b>
</pre>
<pre class="pre-non-highlight-in-pair">
a,b,c
1,2,3
4,5,6
mlr: CSV schema change: first keys "a,b,c"; current keys "a,X,c"
mlr: exiting due to data error
</pre>

* In short, use-cases for CSV-lite and TSV-lite are often found when dealing with CSV/TSV files which are formatted in some non-standard way -- you have a little more flexibility available to you. (As an example of this flexibility: ASV and USV are nothing more than CSV-lite with different values for FS and RS.)

CSV, TSV, CSV-lite, and TSV-lite have in common the `--implicit-csv-header` flag for input and the `--headerless-csv-output` flag for output.

See also the [`--lazy-quotes` flag](reference-main-flag-list.md#csv-only-flags), which can help with CSV files that are not fully compliant with RFC-4180.

### Handling stray quote characters

The [`--lazy-quotes` flag](reference-main-flag-list.md#csv-only-flags) makes two specific
relaxations to RFC-4180 parsing (following the semantics of the
[Go CSV library](https://pkg.go.dev/encoding/csv)): a quote may appear inside an *unquoted*
field, and a non-doubled quote may appear inside a *quoted* field.

What it does **not** change is how quoted fields are delimited. A field whose first character
is a double quote is still a quoted field, and its contents extend -- across field separators
and even line endings -- until the next double quote. In particular, if a field has an
unmatched opening quote, everything up to the next quote character in the file (or the end
of the file) becomes part of that field. This matches the behavior of the Go CSV library
with `LazyQuotes`, as well as Python's `csv` module. For example:

<pre class="pre-highlight-in-pair">
<b>cat data/lazy-quotes.csv</b>
</pre>
<pre class="pre-non-highlight-in-pair">
id,name,flag,city
1,"ACME CORP. INC,Q8,Rome
2,BETA,X,Milan
</pre>

Here the second field of the first data line has an opening quote with no matching close,
so without `--lazy-quotes` we get an error:

<pre class="pre-highlight-in-pair">
<b>mlr --icsv --ojson cat data/lazy-quotes.csv</b>
</pre>
<pre class="pre-non-highlight-in-pair">
mlr: CSV header/data length mismatch 4 != 1 at filename data/lazy-quotes.csv row 2
</pre>

With `--lazy-quotes`, the quoted field silently absorbs the rest of the file -- including
the field separators and the newline -- since there is no closing quote anywhere:

<pre class="pre-highlight-in-pair">
<b>mlr --icsv --ojson --lazy-quotes --allow-ragged-csv-input cat data/lazy-quotes.csv</b>
</pre>
<pre class="pre-non-highlight-in-pair">
[
{
  "id": 1,
  "name": "ACME CORP. INC,Q8,Rome\n2,BETA,X,Milan\n"
}
]
</pre>

If quote characters in your data are really just ordinary data characters -- that is, the
file doesn't use RFC-4180-style quoting at all -- then [CSV-lite](file-formats.md#csvtsvasvusvetc)
is often a better choice, since it splits on the field separator without treating quotes
specially (the literal quote character is retained in the data):

<pre class="pre-highlight-in-pair">
<b>mlr --icsvlite --ojson cat data/lazy-quotes.csv</b>
</pre>
<pre class="pre-non-highlight-in-pair">
[
{
  "id": 1,
  "name": "\"ACME CORP. INC",
  "flag": "Q8",
  "city": "Rome"
},
{
  "id": 2,
  "name": "BETA",
  "flag": "X",
  "city": "Milan"
}
]
</pre>

### Troubleshooting CSV and JSON input

Please see [this page](troubleshooting-csv-and-json-input.md).

## JSON

[JSON](https://json.org) is a format which supports scalars (numbers, strings,
booleans, etc.) as well as "objects" (maps) and "arrays" (lists), while Miller
is a tool for handling **tabular data** only.  By *tabular JSON* I mean the
data is either a sequence of one or more objects, or an array consisting of one
or more objects.  Miller treats JSON objects as name-indexed records.

This means Miller cannot (and should not) handle arbitrary JSON.  In practice,
though, Miller can handle single JSON objects as well as lists of them. The only
kinds of JSON that are unmillerable are single scalars (e.g., file contents `3`)
and arrays of non-object (e.g., file contents `[1,2,3,4,5]`).  Check out
[jq](https://stedolan.github.io/jq/) for a tool that handles all valid JSON.

In short, if you have tabular data represented in JSON -- lists of objects,
either with or without outermost `[...]` -- [then Miller can handle that for
you.

### Single-level JSON objects

An **array of single-level objects** is, quite simply, **a table**:

<pre class="pre-highlight-in-pair">
<b>mlr --json head -n 2 then cut -f color,shape data/json-example-1.json</b>
</pre>
<pre class="pre-non-highlight-in-pair">
[
{
  "color": "yellow",
  "shape": "triangle"
},
{
  "color": "red",
  "shape": "square"
}
]
</pre>

<pre class="pre-highlight-in-pair">
<b>mlr --json head -n 2 then cut -f color,u,v data/json-example-1.json</b>
</pre>
<pre class="pre-non-highlight-in-pair">
[
{
  "color": "yellow",
  "u": 0.632170,
  "v": 0.988721
},
{
  "color": "red",
  "u": 0.219668,
  "v": 0.001257
}
]
</pre>

Single-level JSON data goes back and forth between JSON and tabular formats
in the direct way:

<pre class="pre-highlight-in-pair">
<b>mlr --ijson --opprint head -n 2 then cut -f color,u,v data/json-example-1.json</b>
</pre>
<pre class="pre-non-highlight-in-pair">
color  u        v
yellow 0.632170 0.988721
red    0.219668 0.001257
</pre>

<pre class="pre-highlight-in-pair">
<b>mlr --ijson --opprint cat data/json-example-1.json</b>
</pre>
<pre class="pre-non-highlight-in-pair">
color  shape    flag i  u        v        w        x
yellow triangle 1    11 0.632170 0.988721 0.436498 5.798188
red    square   1    15 0.219668 0.001257 0.792778 2.944117
red    circle   1    16 0.209017 0.290052 0.138103 5.065034
red    square   0    48 0.956274 0.746720 0.775542 7.117831
purple triangle 0    51 0.435535 0.859129 0.812290 5.753095
red    square   0    64 0.201551 0.953110 0.771991 5.612050
purple triangle 0    65 0.684281 0.582372 0.801405 5.805148
yellow circle   1    73 0.603365 0.423708 0.639785 7.006414
yellow circle   1    87 0.285656 0.833516 0.635058 6.350036
purple square   0    91 0.259926 0.824322 0.723735 6.854221
</pre>

### Nested JSON objects

Additionally, Miller can **tabularize nested objects by concatenating keys**. If your processing has
input as well as output in JSON format, JSON structure is preserved throughout the processing:

<pre class="pre-highlight-in-pair">
<b>mlr --json head -n 2 data/json-example-2.json</b>
</pre>
<pre class="pre-non-highlight-in-pair">
[
{
  "flag": 1,
  "i": 11,
  "attributes": {
    "color": "yellow",
    "shape": "triangle"
  },
  "values": {
    "u": 0.632170,
    "v": 0.988721,
    "w": 0.436498,
    "x": 5.798188
  }
},
{
  "flag": 1,
  "i": 15,
  "attributes": {
    "color": "red",
    "shape": "square"
  },
  "values": {
    "u": 0.219668,
    "v": 0.001257,
    "w": 0.792778,
    "x": 2.944117
  }
}
]
</pre>

But if the input format is JSON and the output format is not (or vice versa), then key-concatenation applies:

<pre class="pre-highlight-in-pair">
<b>mlr --ijson --opprint head -n 4 data/json-example-2.json</b>
</pre>
<pre class="pre-non-highlight-in-pair">
flag i  attributes.color attributes.shape values.u values.v values.w values.x
1    11 yellow           triangle         0.632170 0.988721 0.436498 5.798188
1    15 red              square           0.219668 0.001257 0.792778 2.944117
1    16 red              circle           0.209017 0.290052 0.138103 5.065034
0    48 red              square           0.956274 0.746720 0.775542 7.117831
</pre>

This is discussed in more detail on the page [Flatten/unflatten: JSON vs. tabular formats](flatten-unflatten.md).

Use `--jflatsep yourseparatorhere` to specify the string used for key concatenation: this defaults to a single dot.

### JSON-in-CSV

It's quite common to have CSV data that contains stringified JSON as a column.
See the [JSON parse and stringify section](reference-main-data-types.md#json-parse-and-stringify) for ways to
decode these in Miller.

## JSON Lines

[JSON Lines](https://jsonlines.org) is similar to JSON, except:

* UTF-8 encoding must be supported
* There is no outermost `[...]`
* Each record is on a single line

Miller handles this:

<pre class="pre-highlight-in-pair">
<b>mlr --icsv --ojson head -n 2 example.csv</b>
</pre>
<pre class="pre-non-highlight-in-pair">
[
{
  "color": "yellow",
  "shape": "triangle",
  "flag": "true",
  "k": 1,
  "index": 11,
  "quantity": 43.6498,
  "rate": 9.8870
},
{
  "color": "red",
  "shape": "square",
  "flag": "true",
  "k": 2,
  "index": 15,
  "quantity": 79.2778,
  "rate": 0.0130
}
]
</pre>

<pre class="pre-highlight-in-pair">
<b>mlr --icsv --ojsonl head -n 2 example.csv</b>
</pre>
<pre class="pre-non-highlight-in-pair">
{"color": "yellow", "shape": "triangle", "flag": "true", "k": 1, "index": 11, "quantity": 43.6498, "rate": 9.8870}
{"color": "red", "shape": "square", "flag": "true", "k": 2, "index": 15, "quantity": 79.2778, "rate": 0.0130}
</pre>

Note that for _input_ data, either is acceptable: whether you use `--ijson` or `--ijsonl`, Miller
won't reject your input data for lack of outermost `[...]`, nor will it reject your data for placement
of newlines. The difference is on _output_: using `--ojson`, you get outermost `[...]` and pretty-printed
records; using `--ojsonl`, you get no outermost `[...]`, and one line per record.

## YAML

Miller supports YAML as an I/O format in the same spirit as JSON: input can be a single YAML document
that is an object (one record) or an array of objects (one record per element), or multiple YAML
documents separated by `---` (each document is an object or array of objects). Output is either one
YAML document per record (with `---` between documents) or a single YAML document that is an array
of all records, controlled by the same kind of list-wrap behavior as JSON.

Use `--yaml`, `--iyaml`, or `--oyaml` (or `-i yaml` / `-o yaml`). Nested structures and types are
handled like JSON: nested objects become dotted keys when flattened; types are preserved through
the stream.

## PPRINT: Pretty-printed tabular

Miller's pretty-print format is similar to CSV, but with column alignment.  For example, compare

<pre class="pre-highlight-in-pair">
<b>mlr --ocsv cat data/small</b>
</pre>
<pre class="pre-non-highlight-in-pair">
a,b,i,x,y
pan,pan,1,0.346791,0.726802
eks,pan,2,0.758679,0.522151
wye,wye,3,0.204603,0.338318
eks,wye,4,0.381399,0.134188
wye,pan,5,0.573288,0.863624
</pre>

<pre class="pre-highlight-in-pair">
<b>mlr --opprint cat data/small</b>
</pre>
<pre class="pre-non-highlight-in-pair">
a   b   i x        y
pan pan 1 0.346791 0.726802
eks pan 2 0.758679 0.522151
wye wye 3 0.204603 0.338318
eks wye 4 0.381399 0.134188
wye pan 5 0.573288 0.863624
</pre>

Note that while Miller is a line-at-a-time processor and retains input lines in memory only where necessary (e.g., for sort), pretty-print output requires it to accumulate all input lines (so that it can compute maximum column widths) before producing any output. This has two consequences: (a) Pretty-print output will not work in `tail -f` contexts, where Miller will be waiting for an end-of-file marker that never arrives; (b) Pretty-print output for large files is constrained by the available machine memory.

See [Record Heterogeneity](record-heterogeneity.md) for how Miller handles changes of field names within a single data stream.

Since Miller 5.0.0, you can use `--barred` or `--barred-output` with pprint output format:

<pre class="pre-highlight-in-pair">
<b>mlr --opprint --barred cat data/small</b>
</pre>
<pre class="pre-non-highlight-in-pair">
+-----+-----+---+----------+----------+
| a   | b   | i | x        | y        |
+-----+-----+---+----------+----------+
| pan | pan | 1 | 0.346791 | 0.726802 |
| eks | pan | 2 | 0.758679 | 0.522151 |
| wye | wye | 3 | 0.204603 | 0.338318 |
| eks | wye | 4 | 0.381399 | 0.134188 |
| wye | pan | 5 | 0.573288 | 0.863624 |
+-----+-----+---+----------+----------+
</pre>

Since Miller 6.11.0, you can use `--barred-input` with pprint input format:

<pre class="pre-highlight-in-pair">
<b>mlr -o pprint --barred cat data/small | mlr -i pprint --barred-input -o json filter '$b == "pan"'</b>
</pre>
<pre class="pre-non-highlight-in-pair">
[
{
  "a": "pan",
  "b": "pan",
  "i": 1,
  "x": 0.346791,
  "y": 0.726802
},
{
  "a": "eks",
  "b": "pan",
  "i": 2,
  "x": 0.758679,
  "y": 0.522151
},
{
  "a": "wye",
  "b": "pan",
  "i": 5,
  "x": 0.573288,
  "y": 0.863624
}
]
</pre>

Use `--right` to right-align all cells, or `--right-align-numeric` to right-align only the cells
having numeric values, leaving other cells left-aligned. Headers are right-aligned over columns
whose values are all numeric, so that header and data share the same alignment:

<pre class="pre-highlight-in-pair">
<b>mlr --icsv --opprint --right-align-numeric cat example.csv</b>
</pre>
<pre class="pre-non-highlight-in-pair">
color  shape    flag   k index quantity   rate
yellow triangle true   1    11  43.6498 9.8870
red    square   true   2    15  79.2778 0.0130
red    circle   true   3    16  13.8103 2.9010
red    square   false  4    48  77.5542 7.4670
purple triangle false  5    51  81.2290 8.5910
red    square   false  6    64  77.1991 9.5310
purple triangle false  7    65  80.1405 5.8240
yellow circle   true   8    73  63.9785 4.2370
yellow circle   true   9    87  63.5058 8.3350
purple square   false 10    91  72.3735 8.2430
</pre>

<pre class="pre-highlight-in-pair">
<b>mlr --icsv --opprint --barred --right-align-numeric cat example.csv</b>
</pre>
<pre class="pre-non-highlight-in-pair">
+--------+----------+-------+----+-------+----------+--------+
| color  | shape    | flag  |  k | index | quantity |   rate |
+--------+----------+-------+----+-------+----------+--------+
| yellow | triangle | true  |  1 |    11 |  43.6498 | 9.8870 |
| red    | square   | true  |  2 |    15 |  79.2778 | 0.0130 |
| red    | circle   | true  |  3 |    16 |  13.8103 | 2.9010 |
| red    | square   | false |  4 |    48 |  77.5542 | 7.4670 |
| purple | triangle | false |  5 |    51 |  81.2290 | 8.5910 |
| red    | square   | false |  6 |    64 |  77.1991 | 9.5310 |
| purple | triangle | false |  7 |    65 |  80.1405 | 5.8240 |
| yellow | circle   | true  |  8 |    73 |  63.9785 | 4.2370 |
| yellow | circle   | true  |  9 |    87 |  63.5058 | 8.3350 |
| purple | square   | false | 10 |    91 |  72.3735 | 8.2430 |
+--------+----------+-------+----+-------+----------+--------+
</pre>

## Markdown tabular

Markdown format looks like this:

<pre class="pre-highlight-in-pair">
<b>mlr --omd cat data/small</b>
</pre>
<pre class="pre-non-highlight-in-pair">
| a | b | i | x | y |
| --- | --- | --- | --- | --- |
| pan | pan | 1 | 0.346791 | 0.726802 |
| eks | pan | 2 | 0.758679 | 0.522151 |
| wye | wye | 3 | 0.204603 | 0.338318 |
| eks | wye | 4 | 0.381399 | 0.134188 |
| wye | pan | 5 | 0.573288 | 0.863624 |
</pre>

which renders like this when dropped into various web tools (e.g. github.comments):

![pix/omd.png](pix/omd.png)

As of Miller 4.3.0, markdown format is supported only for output, not input; as of Miller 6.11.0, markdown format
is supported for input as well. Use `--imd` for markdown input, `--omd` for markdown output, or `--md` for both.

A literal `|` in a field name or value is escaped as `\|` on output so it isn't mistaken for a column
boundary. On input, `\|` is read back as a literal `|`. Other backslashes are left as they are.

A table row is a single line, so a line break inside a field name or value is written as `<br>`.
On input, `<br>` is left as it is.

By default, markdown cells are not padded -- which renders identically in a Markdown viewer
but can be awkward to read or maintain as raw text. Use `--omd-aligned` to pad each column
to a uniform width so the raw markdown source lines up. This flag implies `--omd`, so you
do not need to pass `--omd` in addition:

<pre class="pre-highlight-in-pair">
<b>mlr --omd-aligned cat data/small</b>
</pre>
<pre class="pre-non-highlight-in-pair">
| a   | b   | i   | x        | y        |
| --- | --- | --- | ---      | ---      |
| pan | pan | 1   | 0.346791 | 0.726802 |
| eks | pan | 2   | 0.758679 | 0.522151 |
| wye | wye | 3   | 0.204603 | 0.338318 |
| eks | wye | 4   | 0.381399 | 0.134188 |
| wye | pan | 5   | 0.573288 | 0.863624 |
</pre>

Use `--md-aligned` to set both input and output to markdown with aligned output. This implies `--md`, so you
do not need to pass `--md` in addition:

<pre class="pre-highlight-non-pair">
<b>mlr --md-aligned cat data/small</b>
</pre>

The `--right-align-numeric` flag also applies to markdown output: numeric columns get a
right-alignment marker (`---:`) in the header-separator line, so they render right-aligned in
Markdown viewers. With `--omd`, since output is streaming, the marker for each column is chosen
from the first record of each same-schema group; with `--omd-aligned`, a column gets the marker
when all its values are numeric, and its header and cell text are right-justified in the raw
markdown as well:

<pre class="pre-highlight-in-pair">
<b>mlr --icsv --omd-aligned --right-align-numeric cat example.csv</b>
</pre>
<pre class="pre-non-highlight-in-pair">
| color  | shape    | flag  |    k | index | quantity |   rate |
| ---    | ---      | ---   | ---: |  ---: |     ---: |   ---: |
| yellow | triangle | true  |    1 |    11 |  43.6498 | 9.8870 |
| red    | square   | true  |    2 |    15 |  79.2778 | 0.0130 |
| red    | circle   | true  |    3 |    16 |  13.8103 | 2.9010 |
| red    | square   | false |    4 |    48 |  77.5542 | 7.4670 |
| purple | triangle | false |    5 |    51 |  81.2290 | 8.5910 |
| red    | square   | false |    6 |    64 |  77.1991 | 9.5310 |
| purple | triangle | false |    7 |    65 |  80.1405 | 5.8240 |
| yellow | circle   | true  |    8 |    73 |  63.9785 | 4.2370 |
| yellow | circle   | true  |    9 |    87 |  63.5058 | 8.3350 |
| purple | square   | false |   10 |    91 |  72.3735 | 8.2430 |
</pre>

## Box: Unicode box-drawing tabular

Box format looks like this:

<pre class="pre-highlight-in-pair">
<b>mlr --icsv --obox cat example.csv</b>
</pre>
<pre class="pre-non-highlight-in-pair">
┌────────┬──────────┬───────┬────┬───────┬──────────┬────────┐
│ color  │ shape    │ flag  │ k  │ index │ quantity │ rate   │
├────────┼──────────┼───────┼────┼───────┼──────────┼────────┤
│ yellow │ triangle │ true  │ 1  │ 11    │ 43.6498  │ 9.8870 │
├────────┼──────────┼───────┼────┼───────┼──────────┼────────┤
│ red    │ square   │ true  │ 2  │ 15    │ 79.2778  │ 0.0130 │
├────────┼──────────┼───────┼────┼───────┼──────────┼────────┤
│ red    │ circle   │ true  │ 3  │ 16    │ 13.8103  │ 2.9010 │
├────────┼──────────┼───────┼────┼───────┼──────────┼────────┤
│ red    │ square   │ false │ 4  │ 48    │ 77.5542  │ 7.4670 │
├────────┼──────────┼───────┼────┼───────┼──────────┼────────┤
│ purple │ triangle │ false │ 5  │ 51    │ 81.2290  │ 8.5910 │
├────────┼──────────┼───────┼────┼───────┼──────────┼────────┤
│ red    │ square   │ false │ 6  │ 64    │ 77.1991  │ 9.5310 │
├────────┼──────────┼───────┼────┼───────┼──────────┼────────┤
│ purple │ triangle │ false │ 7  │ 65    │ 80.1405  │ 5.8240 │
├────────┼──────────┼───────┼────┼───────┼──────────┼────────┤
│ yellow │ circle   │ true  │ 8  │ 73    │ 63.9785  │ 4.2370 │
├────────┼──────────┼───────┼────┼───────┼──────────┼────────┤
│ yellow │ circle   │ true  │ 9  │ 87    │ 63.5058  │ 8.3350 │
├────────┼──────────┼───────┼────┼───────┼──────────┼────────┤
│ purple │ square   │ false │ 10 │ 91    │ 72.3735  │ 8.2430 │
└────────┴──────────┴───────┴────┴───────┴──────────┴────────┘
</pre>

This is the same idea as PPRINT with `--barred-unicode`, except a divider is drawn between every
row, not just after the header -- the same style produced by tools like SQLite's `.mode box`.
As with PPRINT and Markdown-aligned output, Miller must accumulate a same-schema batch of records
before it can compute column widths, so the same streaming caveats apply (see the PPRINT section
above).

Use `--ibox` for box-format input, `--obox` for box-format output, or `--box` for both:

<pre class="pre-highlight-in-pair">
<b>mlr --icsv --obox cat example.csv | mlr --ibox --ojson cat</b>
</pre>
<pre class="pre-non-highlight-in-pair">
[
{
  "color": "yellow",
  "shape": "triangle",
  "flag": "true",
  "k": 1,
  "index": 11,
  "quantity": 43.6498,
  "rate": 9.8870
},
{
  "color": "red",
  "shape": "square",
  "flag": "true",
  "k": 2,
  "index": 15,
  "quantity": 79.2778,
  "rate": 0.0130
},
{
  "color": "red",
  "shape": "circle",
  "flag": "true",
  "k": 3,
  "index": 16,
  "quantity": 13.8103,
  "rate": 2.9010
},
{
  "color": "red",
  "shape": "square",
  "flag": "false",
  "k": 4,
  "index": 48,
  "quantity": 77.5542,
  "rate": 7.4670
},
{
  "color": "purple",
  "shape": "triangle",
  "flag": "false",
  "k": 5,
  "index": 51,
  "quantity": 81.2290,
  "rate": 8.5910
},
{
  "color": "red",
  "shape": "square",
  "flag": "false",
  "k": 6,
  "index": 64,
  "quantity": 77.1991,
  "rate": 9.5310
},
{
  "color": "purple",
  "shape": "triangle",
  "flag": "false",
  "k": 7,
  "index": 65,
  "quantity": 80.1405,
  "rate": 5.8240
},
{
  "color": "yellow",
  "shape": "circle",
  "flag": "true",
  "k": 8,
  "index": 73,
  "quantity": 63.9785,
  "rate": 4.2370
},
{
  "color": "yellow",
  "shape": "circle",
  "flag": "true",
  "k": 9,
  "index": 87,
  "quantity": 63.5058,
  "rate": 8.3350
},
{
  "color": "purple",
  "shape": "square",
  "flag": "false",
  "k": 10,
  "index": 91,
  "quantity": 72.3735,
  "rate": 8.2430
}
]
</pre>

`--right`, `--right-align-numeric`, and `--headerless-output` all work the same as for PPRINT:

<pre class="pre-highlight-in-pair">
<b>mlr --icsv --obox --right-align-numeric cat example.csv</b>
</pre>
<pre class="pre-non-highlight-in-pair">
┌────────┬──────────┬───────┬────┬───────┬──────────┬────────┐
│ color  │ shape    │ flag  │  k │ index │ quantity │   rate │
├────────┼──────────┼───────┼────┼───────┼──────────┼────────┤
│ yellow │ triangle │ true  │  1 │    11 │  43.6498 │ 9.8870 │
├────────┼──────────┼───────┼────┼───────┼──────────┼────────┤
│ red    │ square   │ true  │  2 │    15 │  79.2778 │ 0.0130 │
├────────┼──────────┼───────┼────┼───────┼──────────┼────────┤
│ red    │ circle   │ true  │  3 │    16 │  13.8103 │ 2.9010 │
├────────┼──────────┼───────┼────┼───────┼──────────┼────────┤
│ red    │ square   │ false │  4 │    48 │  77.5542 │ 7.4670 │
├────────┼──────────┼───────┼────┼───────┼──────────┼────────┤
│ purple │ triangle │ false │  5 │    51 │  81.2290 │ 8.5910 │
├────────┼──────────┼───────┼────┼───────┼──────────┼────────┤
│ red    │ square   │ false │  6 │    64 │  77.1991 │ 9.5310 │
├────────┼──────────┼───────┼────┼───────┼──────────┼────────┤
│ purple │ triangle │ false │  7 │    65 │  80.1405 │ 5.8240 │
├────────┼──────────┼───────┼────┼───────┼──────────┼────────┤
│ yellow │ circle   │ true  │  8 │    73 │  63.9785 │ 4.2370 │
├────────┼──────────┼───────┼────┼───────┼──────────┼────────┤
│ yellow │ circle   │ true  │  9 │    87 │  63.5058 │ 8.3350 │
├────────┼──────────┼───────┼────┼───────┼──────────┼────────┤
│ purple │ square   │ false │ 10 │    91 │  72.3735 │ 8.2430 │
└────────┴──────────┴───────┴────┴───────┴──────────┴────────┘
</pre>

A literal `│` (U+2502, the box-drawing vertical bar) in a field name or value is escaped as `\│` on
output so it isn't mistaken for a column boundary. On input, `\│` is read back as a literal `│`.
This mirrors Markdown format's handling of a literal `|` in field names and values.

Only the Unicode-drawn box style is supported for now; an ASCII-only variant (analogous to
PPRINT's plain `--barred`) may be added in a future release.

## XTAB: Vertical tabular

This is perhaps most useful for looking a very wide and/or multi-column data which causes line-wraps on the screen (but see also
[ngrid](https://github.com/twosigma/ngrid/) for an entirely different, very powerful option). Namely:

<pre class="pre-highlight-in-pair">
<b>$ grep -v '^#' /etc/passwd | head -n 6 | mlr --nidx --fs : --opprint cat</b>
</pre>
<pre class="pre-non-highlight-in-pair">
1          2 3  4  5                          6               7
nobody     * -2 -2 Unprivileged User          /var/empty      /usr/bin/false
root       * 0  0  System Administrator       /var/root       /bin/sh
daemon     * 1  1  System Services            /var/root       /usr/bin/false
_uucp      * 4  4  Unix to Unix Copy Protocol /var/spool/uucp /usr/sbin/uucico
_taskgated * 13 13 Task Gate Daemon           /var/empty      /usr/bin/false
_networkd  * 24 24 Network Services           /var/networkd   /usr/bin/false
</pre>

<pre class="pre-highlight-in-pair">
<b>$ grep -v '^#' /etc/passwd | head -n 2 | mlr --nidx --fs : --oxtab cat</b>
</pre>
<pre class="pre-non-highlight-in-pair">
1 nobody
2 *
3 -2
4 -2
5 Unprivileged User
6 /var/empty
7 /usr/bin/false

1 root
2 *
3 0
4 0
5 System Administrator
6 /var/root
7 /bin/sh
</pre>

<pre class="pre-highlight-in-pair">
<b>$ grep -v '^#' /etc/passwd | head -n 2 | \</b>
<b>  mlr --nidx --fs : --ojson \</b>
<b>    label name,password,uid,gid,gecos,home_dir,shell</b>
</pre>
<pre class="pre-non-highlight-in-pair">
[
{
  "name": "nobody",
  "password": "*",
  "uid": -2,
  "gid": -2,
  "gecos": "Unprivileged User",
  "home_dir": "/var/empty",
  "shell": "/usr/bin/false"
},
{
  "name": "root",
  "password": "*",
  "uid": 0,
  "gid": 0,
  "gecos": "System Administrator",
  "home_dir": "/var/root",
  "shell": "/bin/sh"
}
]
</pre>

## DKVP: Key-value pairs

Miller's default file format is DKVP, for **delimited key-value pairs**. Example:

<pre class="pre-highlight-in-pair">
<b>mlr cat data/small</b>
</pre>
<pre class="pre-non-highlight-in-pair">
a=pan,b=pan,i=1,x=0.346791,y=0.726802
a=eks,b=pan,i=2,x=0.758679,y=0.522151
a=wye,b=wye,i=3,x=0.204603,y=0.338318
a=eks,b=wye,i=4,x=0.381399,y=0.134188
a=wye,b=pan,i=5,x=0.573288,y=0.863624
</pre>

Such data is easy to generate, e.g., in Ruby with

<pre class="pre-non-highlight-non-pair">
puts "host=#{hostname},seconds=#{t2-t1},message=#{msg}"
</pre>

<pre class="pre-non-highlight-non-pair">
puts mymap.collect{|k,v| "#{k}=#{v}"}.join(',')
</pre>

or `print` statements in various languages, e.g.

<pre class="pre-non-highlight-non-pair">
echo "type=3,user=$USER,date=$date\n";
</pre>

<pre class="pre-non-highlight-non-pair">
logger.log("type=3,user=$USER,date=$date\n");
</pre>

Fields lacking an IPS will have positional index (starting at 1) used as the key, as in NIDX format. For example, `dish=7,egg=8,flint` is parsed as `"dish" => "7", "egg" => "8", "3" => "flint"` and `dish,egg,flint` is parsed as `"1" => "dish", "2" => "egg", "3" => "flint"`.

As discussed in [Record Heterogeneity](record-heterogeneity.md), Miller handles changes of field names within the same data stream. But using DKVP format, this is particularly natural. One of my favorite use-cases for Miller is in application/server logs, where I log all sorts of lines such as

<pre class="pre-non-highlight-non-pair">
resource=/path/to/file,loadsec=0.45,ok=true
record_count=100, resource=/path/to/file
resource=/some/other/path,loadsec=0.97,ok=false
</pre>

etc., and I log them as needed. Then later, I can use `grep`, `mlr --opprint group-like`, etc. to analyze my logs.

See the [separators page](reference-main-separators.md) regarding how to specify separators other than the default equals sign and comma.

## DKVPX: Key-value pairs with CSV-style quoting

DKVPX is like DKVP but with CSV-style double-quote handling. Keys and values that contain comma, equals, newline, or double-quote are quoted as needed; unquoted keys and values work as in DKVP. Examples: `x=1,y=2,z=3` and `"x,y"="a,b,c",z=3`. Use the `--dkvpx` flag for input and output. See the [separators page](reference-main-separators.md) for IFS/IPS. For simpler data without special characters, use [DKVP](#dkvp-key-value-pairs) instead.

The default is DKVP, not DKVPX, since performance tests show DKVP is approximately 30% faster for cases when quoting is not necessary.

## NIDX: Index-numbered (toolkit style)

With `--inidx --ifs ' ' --repifs`, Miller splits lines on spaces and assigns integer field names starting with 1.

This recapitulates Unix-toolkit behavior.

Example with index-numbered output:

<pre class="pre-highlight-in-pair">
<b>cat data/small</b>
</pre>
<pre class="pre-non-highlight-in-pair">
a=pan,b=pan,i=1,x=0.346791,y=0.726802
a=eks,b=pan,i=2,x=0.758679,y=0.522151
a=wye,b=wye,i=3,x=0.204603,y=0.338318
a=eks,b=wye,i=4,x=0.381399,y=0.134188
a=wye,b=pan,i=5,x=0.573288,y=0.863624
</pre>

<pre class="pre-highlight-in-pair">
<b>mlr --onidx --ofs ' ' cat data/small</b>
</pre>
<pre class="pre-non-highlight-in-pair">
pan pan 1 0.346791 0.726802
eks pan 2 0.758679 0.522151
wye wye 3 0.204603 0.338318
eks wye 4 0.381399 0.134188
wye pan 5 0.573288 0.863624
</pre>

Example with index-numbered input:

<pre class="pre-highlight-in-pair">
<b>cat data/mydata.txt</b>
</pre>
<pre class="pre-non-highlight-in-pair">
oh say can you see
by the dawn's
early light
</pre>

<pre class="pre-highlight-in-pair">
<b>mlr --inidx --ifs ' ' --odkvp cat data/mydata.txt</b>
</pre>
<pre class="pre-non-highlight-in-pair">
1=oh,2=say,3=can,4=you,5=see
1=by,2=the,3=dawn's
1=early,2=light
</pre>

Example with index-numbered input and output:

<pre class="pre-highlight-in-pair">
<b>cat data/mydata.txt</b>
</pre>
<pre class="pre-non-highlight-in-pair">
oh say can you see
by the dawn's
early light
</pre>

<pre class="pre-highlight-in-pair">
<b>mlr --nidx --fs ' ' --repifs cut -f 2,3 data/mydata.txt</b>
</pre>
<pre class="pre-non-highlight-in-pair">
say can
the dawn's
light
</pre>

Note that NIDX and DKVP split each line on the field separator without regard to double quotes: a separator inside a double-quoted string still starts a new field.

<pre class="pre-highlight-in-pair">
<b>cat data/semicolon-quoted.txt</b>
</pre>
<pre class="pre-non-highlight-in-pair">
a;b
"text; text";"more text"
</pre>

<pre class="pre-highlight-in-pair">
<b>mlr --inidx --ifs semicolon --oxtab cat data/semicolon-quoted.txt</b>
</pre>
<pre class="pre-non-highlight-in-pair">
1 a
2 b

1 "text
2  text"
3 "more text"
</pre>

If your data uses RFC-4180-style double-quoting to protect separators inside field values, use CSV format with `--ifs` set to your separator -- along with `--implicit-csv-header` if the file has no header line:

<pre class="pre-highlight-in-pair">
<b>mlr --icsv --ifs semicolon --implicit-csv-header --oxtab cat data/semicolon-quoted.txt</b>
</pre>
<pre class="pre-non-highlight-in-pair">
1 a
2 b

1 text; text
2 more text
</pre>

## DCF (Debian control file)

<pre class="pre-highlight-in-pair">
<b>cat data/sample.dcf</b>
</pre>
<pre class="pre-non-highlight-in-pair">
Package: foo
Version: 1.0
Depends: libc6 (>= 2.0), libfoo (>= 1.2)
Description: A test package.

Package: bar
Version: 2.0
Recommends: foo
Description: Another package.
</pre>

<pre class="pre-highlight-in-pair">
<b>mlr -i dcf -o json cat data/sample.dcf</b>
</pre>
<pre class="pre-non-highlight-in-pair">
[
{
  "Package": "foo",
  "Version": "1.0",
  "Depends": ["libc6 (>= 2.0)", "libfoo (>= 1.2)"],
  "Description": "A test package."
},
{
  "Package": "bar",
  "Version": "2.0",
  "Recommends": ["foo"],
  "Description": "Another package."
}
]
</pre>

## recutils

[GNU recutils](https://www.gnu.org/software/recutils/manual/index.html) is a text-based format for record-oriented databases. Records are `FieldName: Value` lines, one field per line, with records separated by one or more blank lines:

<pre class="pre-highlight-in-pair">
<b>cat data/sample.rec</b>
</pre>
<pre class="pre-non-highlight-in-pair">
# A simple contacts database.

Name: Mr. Foo
Email: foo@example.com
Phone: 555-1234
Notes: Likes long walks
+ on the beach.

Name: Mrs. Bar
Email: bar@example.com
Phone: 555-5678
</pre>

A field's value can be continued onto following lines by prefixing each continuation line with `+`; the continuation is joined onto the value with an embedded newline. (A trailing `\` at the very end of a line is also honored, recutils-style, to join two physical lines into one logical line with no embedded newline.)

Since `#`-prefixed lines are, like every other Miller format, treated as data unless `--skip-comments` or `--pass-comments` is given (see [Comments in data](#comments-in-data)), reading the file above needs `--skip-comments`:

<pre class="pre-highlight-in-pair">
<b>mlr --skip-comments -i recutils -o json cat data/sample.rec</b>
</pre>
<pre class="pre-non-highlight-in-pair">
[
{
  "Name": "Mr. Foo",
  "Email": "foo@example.com",
  "Phone": "555-1234",
  "Notes": "Likes long walks\non the beach."
},
{
  "Name": "Mrs. Bar",
  "Email": "bar@example.com",
  "Phone": "555-5678"
}
]
</pre>

Miller has no notion of recutils' record-descriptor/schema records (lines starting with `%rec:` which declare field types, mandatory fields, keys, and so on) -- those are read and written as ordinary records, with no special interpretation, since Miller is a schema-less stream processor.

A field can also be given an empty value of its own -- just `Name:` with nothing after the colon, not even a space -- with its real value supplied entirely by the `+` continuation line(s) that follow. This is how GNU recutils' own `%doc` record-descriptor field is commonly written:

<pre class="pre-highlight-in-pair">
<b>cat data/sample2.rec</b>
</pre>
<pre class="pre-non-highlight-in-pair">
# A record descriptor whose %doc field has no value of its own -- just a
# bare colon -- with the actual text supplied entirely by the "+"
# continuation line that follows.
# Source: https://www.gnu.org/software/recutils/manual/html_node/A-Little-Example.html

%rec: Book
%doc:
+ A book in my personal collection.

Title: GNU Emacs Manual
Author: Richard M. Stallman
</pre>

<pre class="pre-highlight-in-pair">
<b>mlr --skip-comments -i recutils -o json cat data/sample2.rec</b>
</pre>
<pre class="pre-non-highlight-in-pair">
[
{
  "%rec": "Book",
  "%doc": "A book in my personal collection."
},
{
  "Title": "GNU Emacs Manual",
  "Author": "Richard M. Stallman"
}
]
</pre>

Here the continuation becomes the field's value outright -- unlike the non-empty-value case above, there is no leading embedded newline.

Use `--irecutils`/`--orecutils`/`--recutils` (or `-i recutils`/`-o recutils`) for recutils input/output/both, analogously to `--idcf`/`--odcf`/`--dcf`.

By default, Miller numbers repeated input field names, such as `Author`, `Author_2`, and `Author_3`.
Use `--irecutils --recutils-arrays` to collect repeated fields into an array in the order they occur.
A field that appears only once in a record keeps its scalar value. This option takes precedence over `--no-dedupe-field-names` for recutils input.
JSON and YAML output preserve these arrays. For REC output, GNU recutils rejects the dots in the default flattened field names, such as `Author.1` and `Author.2`.
If `Author_1`, `Author_2` and so on are otherwise unused, `--orecutils --flatsep _` writes valid, distinct fields with those names.
With `--no-auto-flatten`, the REC writer puts the whole array in one field as text. To recreate repeated `Author:` lines, emit one field per array element and use `+` continuation lines for multiline values.

Note: a field value whose last line ends in a literal `\` is ambiguous with an in-progress backslash-continuation on write/re-read, since recutils has no in-value backslash-escaping mechanism. This is a limitation of the recutils format itself, not specific to Miller.

## Data-conversion keystroke-savers

While you can do format conversion using `mlr --icsv --ojson cat myfile.csv`, there are also keystroke-savers for this purpose, such as `mlr --c2j cat myfile.csv`.  For a complete list:

<pre class="pre-highlight-in-pair">
<b>mlr help format-conversion-keystroke-saver-flags</b>
</pre>
<pre class="pre-non-highlight-in-pair">
FORMAT-CONVERSION KEYSTROKE-SAVER FLAGS
As keystroke-savers for format-conversion you may use the following.
The letters c, t, j, l, d, n, x, p, m, and y refer to formats CSV, TSV, JSON, JSON Lines,
DKVP, NIDX, XTAB, PPRINT, markdown, and YAML, respectively. DCF is also supported (use --dcf for DCF in and out).
GNU recutils is also supported (use --recutils for recutils in and out).

| In\out   | CSV      | TSV      | JSON     | JSONL | DKVP  | NIDX  | XTAB  | PPRINT | Markdown | YAML   |
+----------+----------+----------+----------+-------+-------+-------+-------+--------+----------+--------+
| CSV      | --c2c,-c | --c2t    | --c2j    | --c2l | --c2d | --c2n | --c2x | --c2p  | --c2m    | --c2y  |
| TSV      | --t2c    | --t2t,-t | --t2j    | --t2l | --t2d | --t2n | --t2x | --t2p  | --t2m    | --t2y  |
| JSON     | --j2c    | --j2t    | --j2j,-j | --j2l | --j2d | --j2n | --j2x | --j2p  | --j2m    | --j2y  |
| JSONL    | --l2c    | --l2t    | --l2j    | --l2l | --l2d | --l2n | --l2x | --l2p  | --l2m    | --l2y  |
| DKVP     | --d2c    | --d2t    | --d2j    | --d2l | --d2d | --d2n | --d2x | --d2p  | --d2m    | --d2y  |
| NIDX     | --n2c    | --n2t    | --n2j    | --n2l | --n2d | --n2n | --n2x | --n2p  | --n2m    | --n2y  |
| XTAB     | --x2c    | --x2t    | --x2j    | --x2l | --x2d | --x2n | --x2x | --x2p  | --x2m    | --x2y  |
| PPRINT   | --p2c    | --p2t    | --p2j    | --p2l | --p2d | --p2n | --p2x | -p2p   | --p2m    | --p2y  |
| Markdown | --m2c    | --m2t    | --m2j    | --m2l | --m2d | --m2n | --m2x | --m2p  |          | --m2y  |
| YAML     | --y2c    | --y2t    | --y2j    | --y2l | --y2d | --y2n | --y2x | --y2p  | --y2m    | --y2y  |

-p                       Keystroke-saver for `--nidx --fs space --repifs`.
-T                       Keystroke-saver for `--nidx --fs tab`.
</pre>

## Comments in data

You can include comments within your data files, and either have them ignored or passed directly through to the standard output as soon as they are encountered:

<pre class="pre-highlight-in-pair">
<b>mlr help comments-in-data-flags</b>
</pre>
<pre class="pre-non-highlight-in-pair">
COMMENTS-IN-DATA FLAGS
Miller lets you put comments in your data, such as

    # This is a comment for a CSV file
    a,b,c
    1,2,3
    4,5,6

Notes:

* Comments are only honored at the start of a line.
* In the absence of any of the below four options, comments are data like
  any other text. (The comments-in-data feature is opt-in.)
* When `--pass-comments` is used, comment lines are written to standard output
  immediately upon being read; they are not part of the record stream.  Results
  may be counterintuitive. A suggestion is to place comments at the start of
  data files.

--pass-comments          Immediately print commented lines (prefixed by `#`)
                         within the input.
--pass-comments-with {string}
                         Immediately print commented lines within input, with
                         specified prefix. For CSV input format, the prefix
                         must be a single character.
--skip-comments          Ignore commented lines (prefixed by `#`) within the
                         input.
--skip-comments-with {string}
                         Ignore commented lines within input, with specified
                         prefix. For CSV input format, the prefix must be a
                         single character.
</pre>

Examples:

<pre class="pre-highlight-in-pair">
<b>cat data/budget.csv</b>
</pre>
<pre class="pre-non-highlight-in-pair">
# Asana -- here are the budget figures you asked for!
type,quantity
purple,456.78
green,678.12
orange,123.45
</pre>

<pre class="pre-highlight-in-pair">
<b>mlr --skip-comments --icsv --opprint sort -nr quantity data/budget.csv</b>
</pre>
<pre class="pre-non-highlight-in-pair">
type   quantity
green  678.12
purple 456.78
orange 123.45
</pre>

<pre class="pre-highlight-in-pair">
<b>mlr --pass-comments --icsv --opprint sort -nr quantity data/budget.csv</b>
</pre>
<pre class="pre-non-highlight-in-pair">
# Asana -- here are the budget figures you asked for!
type   quantity
green  678.12
purple 456.78
orange 123.45
</pre>

### Adding a comment before the header

`--pass-comments` preserves comments which are already in the input. To insert a new comment at the beginning of the output, use a `begin` block with `put`:

```sh
mlr --csv put 'begin { print "# Generated by Miller" }' input.csv > annotated.csv
```

The `begin` block runs before input records are processed, so the printed line appears before the CSV header. When reading `annotated.csv`, use `--skip-comments` to ignore the new line or `--pass-comments` to retain it.
