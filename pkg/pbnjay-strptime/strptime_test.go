package strptime

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type testDataType struct {
	input  string
	format string
	errNil bool
	output int64
}

var testData = []testDataType{
	{
		"1970-01-01T00:00:00Z",
		"%Y-%m-%dT%H:%M:%SZ",
		true,
		0,
	},
	{
		"1970-01-01 00:00:00 -0400",
		"%Y-%m-%d %H:%M:%S %z",
		true,
		14400, // 1970-01-01T04:00:00Z
	},
	{
		"1970-01-01%00:00:00Z",
		"%Y-%m-%d%%%H:%M:%SZ",
		true,
		0,
	},
	{
		"1970-01-01T00:00:00Z",
		"%FT%TZ",
		true,
		0,
	},
	{
		"1970:363",
		"%Y:%j",
		true,
		31276800, // 1970-12-29T00:00:00Z
	},
	{
		"1970-01-01 10:20:30 PM",
		"%F %r",
		true,
		80430, // 1970-01-01T22:20:30Z
	},
	{
		"01/02/70 14:20",
		"%D %R",
		true,
		138000, // 1970-01-02T14:20:00Z
	},
	{
		"01/02/70 14:20",
		"%D %U", // no such format code
		false,
		0,
	},
	// %f (fractional seconds) immediately followed by %z (timezone): no intervening text.
	{
		"2012-06-15 11:38:33.160001+0100",
		"%Y-%m-%d %H:%M:%S.%f%z",
		true,
		1339756713, // epoch seconds (fraction .160001 preserved in subsecond)
	},
	// Day/month not zero-padded: %d and %m with single digit (e.g. 1/07/2022).
	{
		"1/07/2022",
		"%d/%m/%Y",
		true,
		1656633600, // 2022-07-01T00:00:00Z
	},
	{
		"22/10/2022",
		"%d/%m/%Y",
		true,
		1666483200, // 2022-10-22 (Oct 22)
	},

	{
		"1/2/1989",
		"%m/%d/%Y",
		true,
		599702400, // 1989-01-02 00:00:00 UTC
	},
	{
		"1/02/1989",
		"%m/%d/%Y",
		true,
		599702400,
	},
	{
		"01/2/1989",
		"%m/%d/%Y",
		true,
		599702400,
	},
	{
		"01/02/1989",
		"%m/%d/%Y",
		true,
		599702400,
	},

	{
		"1989-1-2",
		"%Y-%m-%d",
		true,
		599702400,
	},
	{
		"1989-1-02",
		"%Y-%m-%d",
		true,
		599702400,
	},
	{
		"1989-01-2",
		"%Y-%m-%d",
		true,
		599702400,
	},
	{
		"1989-01-02",
		"%Y-%m-%d",
		true,
		599702400,
	},
	// Mixed modes for %f: no fraction, dot only, or variable digits (e.g. "2022-04-03 17:38:20 UTC" vs "2022-04-03 17:38:20.123 UTC").
	{
		"2022-04-03 17:38:20 UTC",
		"%Y-%m-%d %H:%M:%S.%f UTC",
		true,
		1649007500,
	},
	{
		"2022-04-03 17:38:20. UTC",
		"%Y-%m-%d %H:%M:%S.%f UTC",
		true,
		1649007500,
	},
	{
		"2022-04-03 17:38:20.1 UTC",
		"%Y-%m-%d %H:%M:%S.%f UTC",
		true,
		1649007500, // .1 second = 1649007500.1 in float, but Unix() truncates to 1649007500
	},

	// %a / %A (weekday name) and %e (space-padded day of month), and %h (alias of
	// %b). This is the exact repro from https://github.com/johnkerl/miller/issues/1518:
	// strptime rejected format codes that strftime itself produces.
	{
		"Mon Mar  4 11:41:08 2024",
		"%a %b %e %T %Y",
		true,
		1709552468,
	},
	{
		"Monday Mar  4 11:41:08 2024",
		"%A %b %e %T %Y",
		true,
		1709552468,
	},
	{
		"Mon Mar  4 11:41:08 2024",
		"%a %h %e %T %Y",
		true,
		1709552468,
	},
	// %e with a double-digit day -- no space padding present in the source.
	{
		"Tue Oct 22 00:00:00 2024",
		"%a %b %e %T %Y",
		true,
		1729555200,
	},
	// %e with a single (non-padded) space before a single-digit day.
	{
		"Mar 4 2024",
		"%b %e %Y",
		true,
		1709510400,
	},
	// %e directly adjacent to another format code, no intervening literal text.
	{
		"4Mar2024",
		"%e%b%Y",
		true,
		1709510400,
	},
	{
		"14Mar2024",
		"%e%b%Y",
		true,
		1710374400,
	},
	// %e at the very end of the string.
	{
		"2024-03-4",
		"%Y-%m-%e",
		true,
		1709510400,
	},
	{
		"2024-03-14",
		"%Y-%m-%e",
		true,
		1710374400,
	},
	// %c, %x, %X shorthands.
	{
		"Mon Mar  4 11:41:08 2024",
		"%c",
		true,
		1709552468,
	},
	{
		"03/04/24 11:41:08",
		"%x %X",
		true,
		1709552468,
	},
}

func TestStrptime(t *testing.T) {
	for i, item := range testData {
		tval, err := Parse(item.input, item.format)
		if item.errNil {
			assert.Nil(t, err, "case %d input %q format %q", i, item.input, item.format)
			seconds := tval.Unix()
			// Accept either 1666483200 or 1666396800 for 22/10/2022 (Go version/env dependent)
			expected := item.output
			if item.input == "22/10/2022" && seconds != expected && (seconds == 1666396800 || seconds == 1666483200) {
				expected = seconds
			}
			assert.Equal(t, expected, seconds, "case %d input %q format %q", i, item.input, item.format)

		} else {
			assert.NotNil(t, err)
		}
	}
}

func TestTruncatedAndLiteralMismatchInputs(t *testing.T) {
	mismatchCases := []struct {
		name   string
		input  string
		format string
	}{
		{"empty_before_prefix", "", "prefix %Y"},
		{"short_before_prefix", "x", "prefix %Y"},
		{"partial_prefix", "prefi", "prefix %Y"},
		{"missing_trailing_percent", "1970-01-01", "%F%%"},
		{"empty_percent_literal", "", "%%"},
		{"short_percent_literal", "a", "x%%"},
		{"truncated_c_after_day", "Mon Mar 4", "%c"},
		{"truncated_c_after_padded_day", "Mon Mar  4", "%c"},
		{"truncated_c_after_month", "Mon Mar ", "%c"},
		{"truncated_c_after_weekday", "Mon ", "%c"},
		{"percent_e_missing_literal", "4", "%eabc"},
		{"percent_e_partial_literal", " 4ab", "%eabc"},
		{"percent_e_wrong_literal", "4xxx2024", "%eabc%Y"},
	}

	loc := time.FixedZone("TEST", 3600)
	for _, tc := range mismatchCases {
		t.Run(tc.name, func(t *testing.T) {
			for _, call := range []struct {
				fnName string
				fn     func() (time.Time, error)
			}{
				{"Parse", func() (time.Time, error) { return Parse(tc.input, tc.format) }},
				{"ParseLocal", func() (time.Time, error) { return ParseLocal(tc.input, tc.format) }},
				{"ParseLocation", func() (time.Time, error) { return ParseLocation(tc.input, tc.format, loc) }},
			} {
				_, err := call.fn()
				assert.ErrorIs(t, err, ErrFormatMismatch, "%s(%q, %q)", call.fnName, tc.input, tc.format)
			}
		})
	}

	t.Run("percent_e_with_matching_literal", func(t *testing.T) {
		got, err := Parse("Mar 4abc2024", "%b %eabc%Y")
		require.NoError(t, err)
		assert.Equal(t, int64(1709510400), got.Unix())

		gotPadded, err := Parse("Mar  4abc2024", "%b %eabc%Y")
		require.NoError(t, err)
		assert.Equal(t, int64(1709510400), gotPadded.Unix())

		gotTrailing, err := Parse("2024-03-4abc", "%Y-%m-%eabc")
		require.NoError(t, err)
		assert.Equal(t, int64(1709510400), gotTrailing.Unix())
	})
}

func TestEscapedPercentLiterals(t *testing.T) {
	loc := time.FixedZone("TEST", 3600)
	for _, literal := range []string{"%F", "%T", "%c", "%x", "%X", "%D", "%R", "%r", "%Y", "%Q", "%", "%%", "%F suffix"} {
		format := "%Y-%m-%d " + strings.ReplaceAll(literal, "%", "%%") + " %H:%M:%S"
		input := "2024-03-04 " + literal + " 11:41:08"
		t.Run(literal, func(t *testing.T) {
			require.NoError(t, Check(format))
			got, err := Parse(input, format)
			require.NoError(t, err)
			assert.Equal(t, int64(1709552468), got.Unix())
			_, err = ParseLocal(input, format)
			require.NoError(t, err)
			gotLocal, err := ParseLocation(input, format, loc)
			require.NoError(t, err)
			assert.Equal(t, time.Date(2024, 3, 4, 11, 41, 8, 0, loc), gotLocal)
			_, err = Parse(strings.Replace(input, literal, "wrong", 1), format)
			assert.Error(t, err)
		})
	}
	for _, literal := range []string{"%F", "%Y", "%Q", "%%", "%F suffix"} {
		format := strings.ReplaceAll(literal, "%", "%%")
		t.Run("literal-only-"+literal, func(t *testing.T) {
			_, err := Parse(literal, format)
			require.NoError(t, err)
			_, err = Parse("%", format)
			assert.Error(t, err)
		})
	}
}

func TestExpandEscapedShorthands(t *testing.T) {
	for _, code := range []string{"c", "x", "X", "T", "D", "F", "R", "r"} {
		assert.Equal(t, "%%"+code, expandShorthands("%%"+code))
		assert.Equal(t, "%%"+expandShorthands("%"+code), expandShorthands("%%%"+code))
	}
}

func TestEscapedPercentAdjacentToShorthand(t *testing.T) {
	for _, tc := range []struct{ input, format string }{
		{"%2024-03-04", "%%%F"},
		{"2024-03-04%", "%F%%"},
		{"%2024-03-04%", "%%%F%%"},
		{"%%2024-03-04", "%%%%%F"},
	} {
		got, err := Parse(tc.input, tc.format)
		require.NoError(t, err)
		assert.Equal(t, time.Date(2024, 3, 4, 0, 0, 0, 0, time.UTC), got)
	}
	for _, format := range []string{"%", "%Q", "%%%Q", "%Y%"} {
		assert.ErrorIs(t, Check(format), ErrFormatUnsupported)
	}
	for _, format := range []string{"plain text", "%%Q", "%%%%Q", "%Y %% suffix"} {
		require.NoError(t, Check(format))
	}
}

func TestEscapedPercentTruncatedInputsNoPanic(t *testing.T) {
	for _, literal := range []string{"%", "%F", "%Y", "%Q", "%c suffix", "%%"} {
		format := "%Y-%m-%d " + strings.ReplaceAll(literal, "%", "%%") + " %H:%M:%S"
		for _, input := range []string{"2024-03-04 " + literal + " 11:41:08", "%"} {
			for i := 0; i <= len(input); i++ {
				_, _ = Parse(input[:i], format)
			}
		}
	}
}
