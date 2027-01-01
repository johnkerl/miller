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
# Data-cleaning examples

## Checking Boolean values

Here are some ways to use the type-checking options as described in the [Type-checking page](reference-dsl-variables.md#type-checking).  Suppose you have the following data file, with inconsistent typing for boolean. (Also imagine that, for the sake of discussion, we have a million-line file rather than a four-line file, so we can't see it all at once and some automation is called for.)

<pre class="pre-highlight-in-pair">
<b>cat data/het-bool.csv</b>
</pre>
<pre class="pre-non-highlight-in-pair">
name,reachable
barney,false
betty,true
fred,true
wilma,1
</pre>

One option is to coerce everything to boolean, or integer:

<pre class="pre-highlight-in-pair">
<b>mlr --icsv --opprint put '$reachable = boolean($reachable)' data/het-bool.csv</b>
</pre>
<pre class="pre-non-highlight-in-pair">
name   reachable
barney false
betty  true
fred   true
wilma  true
</pre>

<pre class="pre-highlight-in-pair">
<b>mlr --icsv --opprint put '$reachable = int(boolean($reachable))' data/het-bool.csv</b>
</pre>
<pre class="pre-non-highlight-in-pair">
name   reachable
barney 0
betty  1
fred   1
wilma  1
</pre>

A second option is to flag badly formatted data within the output stream:

<pre class="pre-highlight-in-pair">
<b>mlr --icsv --opprint put '$format_ok = is_string($reachable)' data/het-bool.csv</b>
</pre>
<pre class="pre-non-highlight-in-pair">
name   reachable format_ok
barney false     true
betty  true      true
fred   true      true
wilma  1         false
</pre>

Or perhaps to flag badly formatted data outside the output stream:

<pre class="pre-highlight-in-pair">
<b>mlr --icsv --opprint put '</b>
<b>  if (!is_string($reachable)) {eprint "Malformed at NR=".NR}</b>
<b>' data/het-bool.csv</b>
</pre>
<pre class="pre-non-highlight-in-pair">
name   reachable
barney false
betty  true
fred   true
wilma  1
Malformed at NR=4
</pre>

A third way is to abort the process on first instance of bad data:

<pre class="pre-highlight-in-pair">
<b>mlr --csv put '$reachable = asserting_string($reachable)' data/het-bool.csv</b>
</pre>
<pre class="pre-non-highlight-in-pair">
mlr: is_string type-assertion failed at NR=4 FNR=4 FILENAME=data/het-bool.csv
</pre>

## Counting records with missing values

What fraction of requests returned a price? Each row of this made-up file is one request.
A blank price has a reason in the `status` field.

<pre class="pre-highlight-in-pair">
<b>cat data/quote-status.csv</b>
</pre>
<pre class="pre-non-highlight-in-pair">
id,side,size_usd,status,price_per_share_usd
A,buy,1000,ok,15.10
B,buy,1000,no_liquidity,
C,buy,1000,ok,15.17
A,sell,1000,ok,15.05
B,sell,1000,ok,15.11
C,sell,1000,ok,15.08
A,buy,10000,not_quoted,
B,buy,10000,no_liquidity,
C,buy,10000,no_liquidity,
</pre>

First, count the records for each side, size, and status. Then group by just side and size
so that `fraction -p` divides each count by the total number of requests in that group.

<pre class="pre-highlight-in-pair">
<b>mlr --icsv --opprint --ofmt '%.1f' --from data/quote-status.csv \</b>
<b>  count -g side,size_usd,status \</b>
<b>  then fraction -p -g side,size_usd -f count</b>
</pre>
<pre class="pre-non-highlight-in-pair">
side size_usd status       count count_percent
buy  1000     ok           2     66.7
buy  1000     no_liquidity 1     33.3
sell 1000     ok           3     100
buy  10000    not_quoted   1     33.3
buy  10000    no_liquidity 2     66.7
</pre>

Two of the three small buy requests returned a price (66.7%). The large buys have no
prices at all, yet we can still see how often each reason occurred. Filtering out blank
prices before counting would make the small buys appear to have 100% coverage and the
large buys disappear. Using `fraction -f price_per_share_usd` would divide prices by their sum.

If the file has no status column, make a flag from the field you want to check.

<pre class="pre-highlight-in-pair">
<b>mlr --icsv --opprint --ofmt '%.1f' --from data/quote-status.csv \</b>
<b>  put '$has_price = !is_empty($price_per_share_usd)' \</b>
<b>  then count -g side,size_usd,has_price \</b>
<b>  then fraction -p -g side,size_usd -f count</b>
</pre>
<pre class="pre-non-highlight-in-pair">
side size_usd has_price count count_percent
buy  1000     true      2     66.7
buy  1000     false     1     33.3
sell 1000     true      3     100
buy  10000    false     3     100
</pre>

To try both pipelines on a larger file, replace the filename after `--from`
with a local copy of [Feel’s public quote CSV](https://api.feel.cash/v1/stocks/quotes.csv).
It has the same grouping and price fields. The percentages describe the rows in that
snapshot, which changes over time.
