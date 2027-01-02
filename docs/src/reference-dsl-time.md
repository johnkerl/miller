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
# DSL datetime/timezone functions

Dates/times are not a separate data type; Miller uses ints for
[seconds since the epoch](https://en.wikipedia.org/wiki/Unix_time) and strings for formatted
date/times. In this page we take a look at what some of the various options are
for processing datetimes and timezones in your data.

See also the [section on time-related
functions](reference-dsl-builtin-functions.md#time-functions) for
information auto-generated from Miller's online-help strings.

## Epoch seconds

[Seconds since the epoch](https://en.wikipedia.org/wiki/Unix_time), or _Unix
Time_, is seconds (positive, zero, or negative) since midnight January 1 1970
UTC. This representation has several advantages, and is quite common in the
computing world.

Since this is a [number](reference-main-arithmetic.md) in Miller -- 64-bit
signed integer or double-precision floating-point -- it can represent dates
billions of years into the past or future without worry of overflow.  (There is
no [year-2038 problem](https://en.wikipedia.org/wiki/Year_2038_problem) here.)
Being numbers, epoch-seconds are easy to store in databases, communicate over
networks in binary format, etc.  Another benefit of epoch-seconds is that
they're independent of timezone or daylight-savings time.

One minus is that, being just numbers, they're not particularly human-readable
-- hence the to-string and from-string functions described below.  Another
caveat (not really a minus) is that _epoch milliseconds_, rather than epoch
seconds, are common in some contexts, particularly JavaScript. If you ever
(anywhere) see a timestamp for the year 49,000-something -- probably someone is
treating epoch-milliseconds as epoch-seconds.

<pre class="pre-highlight-in-pair">
<b>mlr -n put 'end {</b>
<b>  print sec2gmt(1500000000);</b>
<b>  print sec2gmt(1500000000000);</b>
<b>}'</b>
</pre>
<pre class="pre-non-highlight-in-pair">
2017-07-14T02:40:00Z
49503-02-10T02:40:00Z
</pre>

You can get the current system time, as epoch-seconds, using the
[systime](reference-dsl-builtin-functions.md#systime) DSL function:

<pre class="pre-highlight-in-pair">
<b>mlr --c2p --from example.csv put '$t = systime()'</b>
</pre>
<pre class="pre-non-highlight-in-pair">
color  shape    flag  k  index quantity rate   t
yellow triangle true  1  11    43.6498  9.8870 1634784588.045347
red    square   true  2  15    79.2778  0.0130 1634784588.045385
red    circle   true  3  16    13.8103  2.9010 1634784588.045386
red    square   false 4  48    77.5542  7.4670 1634784588.045393
purple triangle false 5  51    81.2290  8.5910 1634784588.045394
red    square   false 6  64    77.1991  9.5310 1634784588.045417
purple triangle false 7  65    80.1405  5.8240 1634784588.045418
yellow circle   true  8  73    63.9785  4.2370 1634784588.045419
yellow circle   true  9  87    63.5058  8.3350 1634784588.045421
purple square   false 10 91    72.3735  8.2430 1634784588.045422
</pre>

The [systimeint](reference-dsl-builtin-functions.md#systimeint) DSL function
is nothing more than a keystroke-saver for `int(systime())`.

## UTC times with standard format

One way to make epoch-seconds human-readable, while maintaining some of their
benefits such as being independent of timezone and daylight savings, is to use
the [ISO8601](https://en.wikipedia.org/wiki/ISO_8601) format.  This was the
first (and initially only) human-readable date/time format supported by Miller
going all the way back to Miller 1.0.0.

You can get these from epoch-seconds using the
[sec2gmt](reference-dsl-builtin-functions.md#sec2gmt) DSL function.
(Note that the terms _UTC_ and _GMT_ are used interchangeably in Miller.)
We also have [sec2gmtdate](reference-dsl-builtin-functions.md#sec2gmtdate) DSL function.

<pre class="pre-highlight-in-pair">
<b>mlr -n put 'end {</b>
<b>  print sec2gmt(0);</b>
<b>  print sec2gmt(1234567890.123);</b>
<b>  print sec2gmt(-1234567890.123);</b>
<b>  print;</b>
<b>  print sec2gmtdate(0);</b>
<b>  print sec2gmtdate(1234567890.123);</b>
<b>  print sec2gmtdate(-1234567890.123);</b>
<b>}'</b>
</pre>
<pre class="pre-non-highlight-in-pair">
1970-01-01T00:00:00Z
2009-02-13T23:31:30Z
1930-11-18T00:28:29Z

1970-01-01
2009-02-13
1930-11-18
</pre>

## Local times with standard format; specifying timezones

You can use similar formatting for dates in your preferred timezone, not just UTC/GMT.
We have the
[sec2localtime](reference-dsl-builtin-functions.md#sec2localtime),
[sec2localdate](reference-dsl-builtin-functions.md#sec2localdate), and
[localtime2sec](reference-dsl-builtin-functions.md#localtime2sec) DSL functions.

You can specify the timezone using any of the following:

* An environment variable, e.g. `export TZ=Asia/Istanbul` at your system prompt (`set TZ=Asia/Istanbul` in Windows).
* Using the `--tz` flag. This sets the `TZ` environment variable, but only internally to the `mlr` process.
* Within a DSL expression, you can assign to `ENV["TZ"]`.
* By supplying an additional argument to any of the functions with `local` in their names.

Regardless, if you specify an invalid timezone, you'll be clearly notified:

<pre class="pre-highlight-in-pair">
<b>mlr --from example.csv --tz This/Is/A/Typo cat</b>
</pre>
<pre class="pre-non-highlight-in-pair">
mlr: TZ environment variable appears malformed: "This/Is/A/Typo"
</pre>

<pre class="pre-highlight-in-pair">
<b>export TZ=Asia/Istanbul</b>
<b>mlr -n put 'end { print sec2localtime(0) }'</b>
</pre>
<pre class="pre-non-highlight-in-pair">
1970-01-01 02:00:00
</pre>

<pre class="pre-highlight-in-pair">
<b>mlr --tz America/Sao_Paulo -n put 'end { print sec2localtime(0) }'</b>
</pre>
<pre class="pre-non-highlight-in-pair">
1969-12-31 21:00:00
</pre>

<pre class="pre-highlight-in-pair">
<b>mlr -n put 'end {</b>
<b>  ENV["TZ"] = "Asia/Istanbul";</b>
<b>  print sec2localtime(0);</b>
<b>  print sec2localdate(0);</b>
<b>  print localtime2sec("2000-01-02 03:04:05");</b>
<b>  print;</b>
<b>  ENV["TZ"] = "America/Sao_Paulo";</b>
<b>  print sec2localtime(0);</b>
<b>  print sec2localdate(0);</b>
<b>  print localtime2sec("2000-01-02 03:04:05");</b>
<b>}'</b>
</pre>
<pre class="pre-non-highlight-in-pair">
1970-01-01 02:00:00
1970-01-01
946775045

1969-12-31 21:00:00
1969-12-31
946789445
</pre>

<pre class="pre-highlight-in-pair">
<b>mlr -n put 'end {</b>
<b>  print sec2localtime(0, 0, "Asia/Istanbul");</b>
<b>  print sec2localdate(0, "Asia/Istanbul");</b>
<b>  print localtime2sec("2000-01-02 03:04:05", "Asia/Istanbul");</b>
<b>  print;</b>
<b>  print sec2localtime(0, 0, "America/Sao_Paulo");</b>
<b>  print sec2localdate(0, "America/Sao_Paulo");</b>
<b>  print localtime2sec("2000-01-02 03:04:05", "America/Sao_Paulo");</b>
<b>}'</b>
</pre>
<pre class="pre-non-highlight-in-pair">
1970-01-01 02:00:00
1970-01-01
946775045

1969-12-31 21:00:00
1969-12-31
946789445
</pre>

Note that for local times, Miller omits the `T` and the `Z` you see in GMT times.

We also have the
[gmt2localtime](reference-dsl-builtin-functions.md#gmt2localtime) and
[localtime2gmt](reference-dsl-builtin-functions.md#localtime2gmt) convenience functions:

<pre class="pre-highlight-in-pair">
<b>mlr -n put 'end {</b>
<b>  ENV["TZ"] = "Asia/Istanbul";</b>
<b>  print gmt2localtime("1970-01-01T00:00:00Z");</b>
<b>  print localtime2gmt("1970-01-01 00:00:00");</b>
<b>}'</b>
</pre>
<pre class="pre-non-highlight-in-pair">
1970-01-01 02:00:00
1969-12-31T22:00:00Z
</pre>

<pre class="pre-highlight-in-pair">
<b>mlr -n put 'end {</b>
<b>  print gmt2localtime("1970-01-01T00:00:00Z", "America/Sao_Paulo");</b>
<b>  print gmt2localtime("1970-01-01T00:00:00Z", "Asia/Istanbul");</b>
<b>  print localtime2gmt("1970-01-01 00:00:00",  "America/Sao_Paulo");</b>
<b>  print localtime2gmt("1970-01-01 00:00:00",  "Asia/Istanbul");</b>
<b>}'</b>
</pre>
<pre class="pre-non-highlight-in-pair">
1969-12-31 21:00:00
1970-01-01 02:00:00
1970-01-01T03:00:00Z
1969-12-31T22:00:00Z
</pre>

## Custom formats: strptime and strftime

The to-string and from-string functions we've seen so far are low-keystroking:
with a little bit of typing you can convert datetimes to/from epoch seconds.
The minus, however, is flexibility. This is where the
[strftime](reference-dsl-builtin-functions.md#strftime) and
[strptime](reference-dsl-builtin-functions.md#strptime) functions come into play.

Notes:

* The names `strftime` and `strptime` far predate Miller; they were chosen for familiarity. The `f` is for _format_: from epoch-seconds to human-readable string. The `p` is for _parse_: for doing the reverse.
* Even though Miller is written in Go as of Miller 6, it still largely preserves [C-like](https://en.wikipedia.org/wiki/C_date_and_time_functions#strftime) `strftime` and `strptime` semantics. As noted below, not all format strings used by the C library are recognized.
  * For `strftime`, this is thanks to [https://github.com/lestrrat-go/strftime](https://github.com/lestrrat-go/strftime), with a Miller-specific modification for fractional seconds.
  * For `strptime`, this is thanks to [https://github.com/pbnjay/strptime](https://github.com/pbnjay/strptime), with Miller-specific modifications.
* Miller uses English weekday and month names for both formatting and parsing, including `%a`, `%A`, `%b`, `%B`, and `%h`. `%p` uses `AM` and `PM`. The `LANG`, `LC_TIME`, and `LC_ALL` environment variables do not select another language or change the date/time formats below. This also applies to `strftime_local` and `strptime_local`: `local` selects a timezone, not a language or locale.

For example, even with Russian locale settings, the names are English. Use numeric months when exchanging dates without language-specific names:

<pre class="pre-highlight-in-pair">
<b>LANG=ru_RU.UTF-8 LC_TIME=ru_RU.UTF-8 LC_ALL=ru_RU.UTF-8 mlr -n put 'begin {</b>
<b>  print strftime(0, "%A, %d %B %Y, %H:%M");</b>
<b>  print strptime("01 January 1970", "%d %B %Y");</b>
<b>  print strptime("04September2024", "%d%B%Y");</b>
<b>  print strftime(0, "%Y-%m-%d");</b>
<b>}'</b>
</pre>
<pre class="pre-non-highlight-in-pair">
Thursday, 01 January 1970, 00:00
0
1725408000
1970-01-01
</pre>

Available format strings for `strftime`, taken directly from [https://github.com/lestrrat-go/strftime](https://github.com/lestrrat-go/strftime) except for `%1..%9`, `%s`, `%N`, and `%O` which are Miller-specific additions:

| Pattern | Description |
|---------|-------------|
| `%A` | full English weekday name |
| `%a` | abbreviated English weekday name |
| `%B` | full English month name |
| `%b` | abbreviated English month name |
| `%C` | (year / 100) as decimal number; single digits are preceded by a zero |
| `%c` | equivalent to `%a %b %e %H:%M:%S %Y` |
| `%D` | equivalent to `%m/%d/%y` |
| `%d` | day of the month as a decimal number (01-31) |
| `%e` | the day of the month as a decimal number (1-31); single digits are preceded by a blank |
| `%F` | equivalent to `%Y-%m-%d` |
| `%H` | the hour (24-hour clock) as a decimal number (00-23) |
| `%h` | same as `%b` |
| `%I` | the hour (12-hour clock) as a decimal number (01-12) |
| `%j` | the day of the year as a decimal number (001-366) |
| `%k` | the hour (24-hour clock) as a decimal number (0-23); single digits are preceded by a blank |
| `%l` | the hour (12-hour clock) as a decimal number (1-12); single digits are preceded by a blank |
| `%M` | the minute as a decimal number (00-59) |
| `%m` | the month as a decimal number (01-12) |
| `%n` | a newline |
| `%N` | zero-padded nanoseconds |
| `%O` | non-zero-padded nanoseconds |
| `%p` | `AM` or `PM`, as appropriate |
| `%R` | equivalent to `%H:%M` |
| `%r` | equivalent to `%I:%M:%S %p` |
| `%s` | integer seconds since the epoch |
| `%S` | the second as a decimal number (00-60) |
| `%1S`, ..., `%9S` | the second as a decimal number (00-60) with 1..9 decimal places, respectively |
| `%T` | equivalent to `%H:%M:%S` |
| `%t` | a tab |
| `%U` | the week number of the year (Sunday as the first day of the week) as a decimal number (00-53) |
| `%u` | the weekday (Monday as the first day of the week) as a decimal number (1-7) |
| `%V` | the week number of the year (Monday as the first day of the week) as a decimal number (01-53) |
| `%v` | equivalent to `%e-%b-%Y` |
| `%W` | the week number of the year (Monday as the first day of the week) as a decimal number (00-53) |
| `%w` | the weekday (Sunday as the first day of the week) as a decimal number (0-6) |
| `%X` | equivalent to `%H:%M:%S` |
| `%x` | equivalent to `%m/%d/%y` |
| `%Y` | the year with century as a decimal number |
| `%y` | the year without century as a decimal number (00-99) |
| `%Z` | the time zone name |
| `%z` | the time zone offset from UTC |
| `%%` | a `%` |

Available format strings for `strptime`:

| Pattern | Description |
|---------|-------------|
| `%%` |  A literal '%' character. |
| `%a` |  Abbreviated English weekday name. |
| `%A` |  Full English weekday name. |
| `%b` |  Abbreviated English month name. |
| `%B` |  Full English month name. |
| `%c` |  Equivalent to `%a %b %e %H:%M:%S %Y`. |
| `%C` |  Century number (year / 100), 00–99; leading zero optional. |
| `%d` |  Day of the month as a zero-padded decimal number. |
| `%D` |  Equivalent to `%m/%d/%y`. |
| `%e` |  Day of the month as a space-padded decimal number. |
| `%f` |  Microsecond as a decimal number, zero-padded on the left. |
| `%F` |  Equivalent to `%Y-%m-%d`. |
| `%g` |  ISO 8601 week-based year without century as a zero-padded decimal number (00-99). |
| `%G` |  ISO 8601 week-based year with century as a four-digit decimal number. |
| `%h` |  Same as `%b`. |
| `%H` |  Hour (24-hour clock) as a zero-padded decimal number. |
| `%I` |  Hour (12-hour clock) as a zero-padded decimal number. |
| `%j` |  Three-digit day of year, like 004 or 363. |
| `%k` |  Hour (24-hour clock, 0–23) as a space-padded decimal number. |
| `%l` |  Hour (12-hour clock, 1–12) as a space-padded decimal number. |
| `%m` |  Month as a zero-padded decimal number. |
| `%M` |  Minute as a zero-padded decimal number. |
| `%n` |  Zero or more whitespace characters (same as `%t`). |
| `%N` |  Nanoseconds as exactly nine decimal digits. |
| `%p` |  `AM` or `PM`. |
| `%r` |  Equivalent to `%I:%M:%S %p`. |
| `%R` |  Equivalent to `%H:%M`. |
| `%s` |  Integer seconds since the epoch, optionally negative. |
| `%S` |  Second as a zero-padded decimal number. |
| `%1S`, ..., `%9S` |  Second with exactly 1 through 9 fractional digits, respectively. |
| `%t` |  Zero or more whitespace characters (same as `%n`). |
| `%T` |  Equivalent to `%H:%M:%S`. |
| `%u` |  Numeric weekday, Monday (1) through Sunday (7). |
| `%U` |  Sunday-based calendar week number (00-53), one or two digits. |
| `%v` |  Equivalent to `%e-%b-%Y`. |
| `%V` |  ISO 8601 week number of the year (Monday as the first day of the week, 01-53). |
| `%w` |  Numeric weekday, Sunday (0) through Saturday (6). |
| `%W` |  Monday-based calendar week number (00-53), one or two digits. |
| `%x` |  Equivalent to `%m/%d/%y`. |
| `%X` |  Equivalent to `%H:%M:%S`. |
| `%y` |  Year without century as a zero-padded decimal number. |
| `%Y` |  Year with century as a decimal number. |
| `%z` |  UTC offset in the form +HHMM or -HHMM. |
| `%Z` |  Time zone name. UTC, EST, CST -- only if you're in that timezone. |

Weekday fields (`%a`, `%A`, `%u`, and `%w`) are parsed but do not by themselves set or validate calendar dates.
With an ISO week-based year (`%G` or `%g`) and week number (`%V`), they resolve an ISO 8601 week date,
which can fall in a different calendar year.

With a calendar year (`%Y` or `%y`) and a weekday, `%U` or `%W` resolves a date that must fall in that
calendar year. Week `01` starts on the first Sunday (`%U`) or Monday (`%W`) of the year; earlier days
are in week `00`. For example, Monday, `2024-01-01` is `2024-00-1` with `%Y-%U-%w` and `2024-01-1`
with `%Y-%W-%u`.

An incomplete or invalid week date is an error unless a complete calendar date (`%Y`/`%y` with month
and day, or with `%j`) or `%s` already determines the date. In that case, week numbers are still
checked against their allowed ranges, but are not used to resolve the date.

Century (`%C`) combines with `%y` (defaulting the year within the century to `00` when `%y` is absent); when `%Y` is also present, `%Y` determines the year.

With `%s`, the result is that number of seconds since the epoch, regardless of timezone. A fraction read with `%f` or `%N` is added to it, so `-1.5` with `%s.%f` is `-0.5`, matching how `strftime` writes `%s` and `%N`. Any other fields are parsed but not used.

Examples:

<pre class="pre-highlight-in-pair">
<b>mlr -n put 'end {</b>
<b>  print strftime(0, "%Y-%m-%dT%H:%M:%SZ");</b>
<b>  print strftime(0, "%FT%TZ");</b>
<b>  print strfntime(123, "%N");</b>
<b>  print strfntime(123, "%O");</b>
<b>}'</b>
</pre>
<pre class="pre-non-highlight-in-pair">
1970-01-01T00:00:00Z
1970-01-01T00:00:00Z
000000123
123
</pre>

<pre class="pre-highlight-in-pair">
<b>mlr -n put 'end {</b>
<b>  ENV["TZ"] = "Asia/Istanbul";</b>
<b>  print strftime(0, "%Y-%m-%d %H:%M:%S");</b>
<b>  print strftime(0, "%Y-%m-%d %H:%M:%S %Z");</b>
<b>  print strftime(0, "%Y-%m-%d %H:%M:%S %z");</b>
<b>  print strftime(0, "%A, %B %e, %Y");</b>
<b>  print strftime(123456789, "%I:%M %p");</b>
<b>}'</b>
</pre>
<pre class="pre-non-highlight-in-pair">
1970-01-01 00:00:00
1970-01-01 00:00:00 UTC
1970-01-01 00:00:00 +0000
Thursday, January  1, 1970
09:33 PM
</pre>

## A note on timezones

A note on timezones for `strptime`:

* Three-letter timezone names such as `CST` are recognized _only if you're in them_. (`UTC` is an exception.) This is because these aren't globally unique: `CST` can stand for `Central Standard Time`, `_Cuba Standard Time`, `_China Standard Time`, etc.
* Timezone specifiers which _are_ globally unique are of the form `-0400` and `+0500`.
* Specifiers like `-04:30`, `UTC-8`, and `Asia/Istanbul` were not supported in Miller 5 (which used the C `strptime` library), and are likewise not supported in Miller 6. See however the `TZ` environment-variable examples below.
* If you wish to match a final `Z` in the input, use a final `Z` in the format string. For example (see [ISO8601](https://en.wikipedia.org/wiki/ISO_8601)) you can match the timestamp `1970-01-01T00:00:00Z` using the format string `%FT%TZ`.

## Fractional seconds

For historical reasons, Miller's `strftime` and `strptime` use different format specifications for fractional seconds. Examples:

<pre class="pre-highlight-in-pair">
<b>mlr -n put 'end {</b>
<b>  print strftime(123456.789, "%Y-%m-%d %H:%M:%S");</b>
<b>  print strftime(123456.789, "%Y-%m-%d %H:%M:%1S");</b>
<b>  print strftime(123456.789, "%Y-%m-%d %H:%M:%3S");</b>
<b>  print strftime(123456.789, "%Y-%m-%d %H:%M:%6S");</b>
<b>  print strptime("1970-01-02 10:17:36.789000", "%Y-%m-%d %H:%M:%S");</b>
<b>  print strptime("1970-01-02 10:17:36.789000", "%Y-%m-%d %H:%M:%S.%f");</b>
<b>}'</b>
</pre>
<pre class="pre-non-highlight-in-pair">
1970-01-02 10:17:36
1970-01-02 10:17:36.7
1970-01-02 10:17:36.789
1970-01-02 10:17:36.789000
123456.789
123456.789
</pre>

When reading timestamps with numeric offsets, `strptime` accepts both whole and fractional seconds
with `%FT%T.%f%z`. For example, the same format reads `2024-02-29T08:45:20+0530` and
`2024-02-29T08:45:20.125+0530`.

## strptime_local and strftime_local

We also have
[strftimelocal](reference-dsl-builtin-functions.md#strftimelocal) and
[strptimelocal](reference-dsl-builtin-functions.md#strptimelocal):

<pre class="pre-highlight-in-pair">
<b>mlr -n put 'end {</b>
<b>  ENV["TZ"] = "America/Anchorage";</b>
<b>  print strftime_local(0, "%Y-%m-%d %H:%M:%S %Z");</b>
<b>  print strftime_local(0, "%Y-%m-%d %H:%M:%S %z");</b>
<b>  print strftime_local(0, "%A, %B %e, %Y");</b>
<b>  print strptime_local("2020-03-01 00:00:00", "%Y-%m-%d %H:%M:%S");</b>
<b>  print;</b>
<b>  ENV["TZ"] = "Asia/Hong_Kong";</b>
<b>  print strftime_local(0, "%Y-%m-%d %H:%M:%S %Z");</b>
<b>  print strftime_local(0, "%Y-%m-%d %H:%M:%S %z");</b>
<b>  print strftime_local(0, "%A, %B %e, %Y");</b>
<b>  print strptime_local("2020-03-01 00:00:00", "%Y-%m-%d %H:%M:%S");</b>
<b>}'</b>
</pre>
<pre class="pre-non-highlight-in-pair">
1969-12-31 14:00:00 AHST
1969-12-31 14:00:00 -1000
Wednesday, December 31, 1969
1583053200

1970-01-01 08:00:00 HKT
1970-01-01 08:00:00 +0800
Thursday, January  1, 1970
1582992000
</pre>

<pre class="pre-highlight-in-pair">
<b>mlr -n put 'end {</b>
<b>  print strftime_local(0, "%Y-%m-%d %H:%M:%S %Z", "America/Anchorage");</b>
<b>  print strftime_local(0, "%Y-%m-%d %H:%M:%S %z", "America/Anchorage");</b>
<b>  print strftime_local(0, "%A, %B %e, %Y",        "America/Anchorage");</b>
<b>  print strptime_local("2020-03-01 00:00:00", "%Y-%m-%d %H:%M:%S", "America/Anchorage");</b>
<b>  print;</b>
<b>  print strftime_local(0, "%Y-%m-%d %H:%M:%S %Z", "Asia/Hong_Kong");</b>
<b>  print strftime_local(0, "%Y-%m-%d %H:%M:%S %z", "Asia/Hong_Kong");</b>
<b>  print strftime_local(0, "%A, %B %e, %Y",        "Asia/Hong_Kong");</b>
<b>  print strptime_local("2020-03-01 00:00:00", "%Y-%m-%d %H:%M:%S", "Asia/Hong_Kong");</b>
<b>}'</b>
</pre>
<pre class="pre-non-highlight-in-pair">
1969-12-31 14:00:00 AHST
1969-12-31 14:00:00 -1000
Wednesday, December 31, 1969
1583053200

1970-01-01 08:00:00 HKT
1970-01-01 08:00:00 +0800
Thursday, January  1, 1970
1582992000
</pre>

## Relative times

You can get the seconds since the Miller process start using
[uptime](reference-dsl-builtin-functions.md#uptime):

<pre class="pre-highlight-in-pair">
<b>mlr --c2p --from example.csv put '$u=uptime()'</b>
</pre>
<pre class="pre-non-highlight-in-pair">
color  shape    flag  k  index quantity rate   u
yellow triangle true  1  11    43.6498  9.8870 0.0011110305786132812
red    square   true  2  15    79.2778  0.0130 0.0011241436004638672
red    circle   true  3  16    13.8103  2.9010 0.0011250972747802734
red    square   false 4  48    77.5542  7.4670 0.0011301040649414062
purple triangle false 5  51    81.2290  8.5910 0.0011301040649414062
red    square   false 6  64    77.1991  9.5310 0.002481222152709961
purple triangle false 7  65    80.1405  5.8240 0.0024831295013427734
yellow circle   true  8  73    63.9785  4.2370 0.0024831295013427734
yellow circle   true  9  87    63.5058  8.3350 0.0024852752685546875
purple square   false 10 91    72.3735  8.2430 0.002485990524291992
</pre>

Time-differences can be done in seconds, of course; you can also use the following if you like:

<pre class="pre-highlight-in-pair">
<b>mlr -F | grep hms</b>
</pre>
<pre class="pre-non-highlight-in-pair">
dhms2fsec  (class=time #args=1) Recovers floating-point seconds as in dhms2fsec("5d18h53m20.250000s") = 500000.250000
dhms2sec  (class=time #args=1) Recovers integer seconds as in dhms2sec("5d18h53m20s") = 500000
fsec2dhms  (class=time #args=1) Formats floating-point seconds as in fsec2dhms(500000.25) = "5d18h53m20.250000s"
fsec2hms  (class=time #args=1) Formats floating-point seconds as in fsec2hms(5000.25) = "01:23:20.250000"
hms2fsec  (class=time #args=1) Recovers floating-point seconds as in hms2fsec("01:23:20.250000") = 5000.250000
hms2sec  (class=time #args=1) Recovers integer seconds as in hms2sec("01:23:20") = 5000
sec2dhms  (class=time #args=1) Formats integer seconds as in sec2dhms(500000) = "5d18h53m20s"
sec2hms  (class=time #args=1) Formats integer seconds as in sec2hms(5000) = "01:23:20"
</pre>

## Calendar differences between dates

The [datediff](reference-dsl-builtin-functions.md#datediff) function computes the difference
between two dates in calendar units, in the manner of the `DATEDIF` function found in spreadsheet
programs. Its first two arguments are seconds since the epoch, as produced by
[strptime](reference-dsl-builtin-functions.md#strptime); the third is one of `"y"`, `"m"`, or `"d"`
for complete years, complete months, or days between the two dates, or `"ym"`, `"yd"`, or `"md"`
for months ignoring years, days ignoring years, or days ignoring months and years, respectively:

<pre class="pre-highlight-in-pair">
<b>mlr -n put 'end {</b>
<b>  t1 = strptime("2001-06-01", "%Y-%m-%d");</b>
<b>  t2 = strptime("2002-08-15", "%Y-%m-%d");</b>
<b>  print datediff(t1, t2, "y");</b>
<b>  print datediff(t1, t2, "m");</b>
<b>  print datediff(t1, t2, "d");</b>
<b>  print datediff(t1, t2, "ym");</b>
<b>  print datediff(t1, t2, "yd");</b>
<b>  print datediff(t1, t2, "md");</b>
<b>}'</b>
</pre>
<pre class="pre-non-highlight-in-pair">
1
14
440
2
75
14
</pre>

Differences are computed on calendar dates in GMT, ignoring any time-of-day parts. Unlike the
spreadsheet versions, which error when the first date is after the second, `datediff` negates the
result in that case.

## Timezone troubleshooting

Since Miller applies your `TZ` environment variable at startup, a timezone problem can make _any_
Miller command fail immediately -- even one that does nothing with times, such as `mlr --csv cat
example.csv`. The symptom is an error message like

<pre class="pre-non-highlight-non-pair">
mlr: TZ environment variable appears malformed: "..."
</pre>

or, from Miller 6.6.0 and earlier, the underlying error from the Go `time` library:

<pre class="pre-non-highlight-non-pair">
mlr :  time: invalid location name
</pre>

There are two distinct causes.

**Cause 1: an invalid timezone name or an unreadable timezone file.** `TZ` accepts
[IANA timezone names](https://en.wikipedia.org/wiki/List_of_tz_database_time_zones) such as
`America/New_York`, the special values `UTC` and `Local`, and absolute paths to TZif files such as
`/usr/share/zoneinfo/US/Eastern`. An optional leading colon is accepted, as in `:UTC` or
`:/etc/localtime`:

<pre class="pre-highlight-in-pair">
<b>TZ=:UTC mlr -n put 'begin { print sec2localtime(0) }'</b>
</pre>
<pre class="pre-non-highlight-in-pair">
1970-01-01 00:00:00
</pre>

These forms work at startup, with `--tz`, and when changing `ENV["TZ"]` in the DSL. File-backed
timezones retain their transition rules; they are not reduced to the current numeric offset.
The file must be readable, must contain valid TZif data, and must not exceed Go's timezone-file
size limit of 10 MiB. Invalid names and invalid files still produce an error rather than silently
falling back to UTC. Timezone arguments passed directly to functions such as `sec2localtime`
continue to use timezone names, not file paths.

For an invalid name, use a valid IANA name. For a file, check its path, permissions, and contents.
Unsetting `TZ` uses the system's local-time setting at startup. Setting it to `""` also requires
no database lookup; changing it to an empty value within the DSL leaves the current timezone
unchanged.

**Cause 2: the timezone database is missing.** Go programs such as Miller normally read timezone
definitions from a database on the host system, and (unlike C programs) don't fall back to any
built-in copy. If that database is absent, even a perfectly valid name fails:

<pre class="pre-highlight-in-pair">
<b>mlr --csv cat example.csv</b>
</pre>
<pre class="pre-non-highlight-in-pair">
mlr: TZ environment variable appears malformed: "Asia/Taipei"
</pre>

The database is normally present on Linux and macOS (at `/usr/share/zoneinfo`), but is often missing on:

* Windows, with Miller 6.25.0 and below -- unless [Go itself is installed](https://go.dev/doc/install), since the Go toolchain ships a copy of the database (you don't need to _use_ Go; merely installing it suffices). Later versions of `mlr.exe` have a copy built in.
* Cygwin, unless a package providing a full timezone database is installed.
* Minimal Linux environments such as Alpine-based or `scratch` Docker containers, where the database is an optional package.

Remedies, in decreasing order of thoroughness:

* Install the timezone database: `apk add tzdata` on Alpine, `apt-get install tzdata` on
  Debian/Ubuntu, `zypper install timezone` on SLES and openSUSE, and so on; on Windows,
  use a version of Miller above 6.25.0, or install Go as noted above.
* Point the `ZONEINFO` environment variable at a zoneinfo directory or zip file -- the Go `time`
  library checks it before the default system locations. For example, a Go installation provides
  one at `$GOROOT/lib/time/zoneinfo.zip`.
* Avoid timezone-name lookups altogether: leave `TZ` unset (or set to `""` or `UTC`, which need no
  database), use the UTC-oriented functions such as
  [sec2gmt](reference-dsl-builtin-functions.md#sec2gmt) and
  [strftime](reference-dsl-builtin-functions.md#strftime), and use numeric fixed offsets such as
  `+0200` (matched by `%z` in [strptime](reference-dsl-builtin-functions.md#strptime) format
  strings) rather than timezone names.

## References

* Non-Miller-specific list of formatting characters for `strftime` and `strptime`: [https://devhints.io/strftime](https://devhints.io/strftime)
* List of valid timezone names: [https://en.wikipedia.org/wiki/List_of_tz_database_time_zones](https://en.wikipedia.org/wiki/List_of_tz_database_time_zones)
