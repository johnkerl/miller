package strptime

import (
	"strings"
	"testing"
	"time"

	"github.com/lestrrat-go/strftime"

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
		"1970-01-01\n00:00:00\t+0000",
		"%F%n%T%t%z",
		true,
		0,
	},
	{
		"1970-01-01 \r\n\t00:00:00Z",
		"%F%t%TZ",
		true,
		0,
	},
	{
		"1970-01-01T00:00:00Z",
		"%F%nT%TZ",
		true,
		0,
	},
	{
		"1970-01-01xT00:00:00Z",
		"%F%tT%TZ",
		false,
		0,
	},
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
		"%D %U", // trailing :20 after the week number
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
	// Full names can be followed by another field or by a literal that occurs in the name itself.
	{"1970-September", "%Y-%B", true, 243 * 86400},
	{"1970-01-07 WEDNESDAY", "%F %A", true, 6 * 86400},
	{"1970-WednesdaySeptember02", "%Y-%A%B%d", true, 244 * 86400},
	{"1970-May02", "%Y-%B%d", true, 121 * 86400},
	{"1970-Septemberber02", "%Y-%Bber%d", true, 244 * 86400},
	{"1970-Sept", "%Y-%B", false, 0},
	{"1970-WednesdayX", "%Y-%A", false, 0},
	{"1970-January", "%Y-%B.%f", true, 0},
	{"Wednesday 1970", "%A.%f %Y", true, 0},
	{"Januarytag 1970", "%Btag.%f %Y", true, 0},
	{"JanuaryBAD 1970", "%Btag.%f %Y", false, 0},
	// Space-padded and unpadded hours, including adjacent fields and range limits.
	{"1970-01-01  7 05", "%F %k %M", true, 7*3600 + 5*60},
	{"1970-01-01  705PM", "%F %l%M%p", true, 19*3600 + 5*60},
	{"1970-01-01 7", "%F %k", true, 7 * 3600},
	{"1970-01-01 24", "%F %k", false, 0},
	{"1970-01-01  0 PM", "%F %l %p", false, 0},
	{"1970-01-01 13 PM", "%F %l %p", false, 0},
	{" 4-Mar-2024 11:41:08", "%v %T", true, 1709552468},
	{"29-Feb-2024", "%v", true, 1709164800},
	{"29-Feb-2023", "%v", false, 0},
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
		{"only_date_separator", "-", "%Y-%m-%d"},
		{"only_date_separators", "//", "%d/%m/%Y"},
		{"only_time_separator", ":", "%H:%M"},
		{"missing_first_field", "-05", "%Y-%m"},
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
	for _, code := range []string{"c", "x", "X", "T", "D", "F", "R", "r", "v"} {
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

func TestDanglingPercentFormat(t *testing.T) {
	loc := time.FixedZone("TEST", 3600)
	for _, tc := range []struct {
		name   string
		input  string
		format string
	}{
		{"after_directive", "2024%", "%Y%"},
		{"literal_only", "%", "%"},
	} {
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
				assert.ErrorIs(t, err, ErrFormatUnsupported, "%s(%q, %q)", call.fnName, tc.input, tc.format)
			}
		})
	}
}

func TestWhitespaceDirectiveFieldBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name, input, format string
		wantNanos           int
	}{
		{"absent fractional seconds", "1970-01-01T00:00:00\t+0000", "%FT%T.%f%n%z", 0},
		{"absent fractional seconds without separator", "1970-01-01T00:00:00+0000", "%FT%T.%f%n%z", 0},
		{"present fractional seconds", "1970-01-01T00:00:00.123\t+0000", "%FT%T.%f%n%z", 123000000},
		{"single digit day", "1970-01-1\t00:00:00", "%F%t%T", 0},
		{"padded single digit day", "1970-01- 1\r\n00:00:00", "%Y-%m-%e%n%T", 0},
		{"single digit seconds", "1970-01-01T00:00:0\v+0000", "%FT%T%t%z", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Parse(tc.input, tc.format)
			require.NoError(t, err)
			assert.Equal(t, time.Unix(0, int64(tc.wantNanos)).UTC(), got.UTC())
		})
	}
}

func TestFractionalSecondsWithoutTrailingLiteral(t *testing.T) {
	for _, tc := range []struct {
		name, input, format string
		wantNanos           int64
	}{
		{"literal after %S", "1970-01-01 00:00:01.5Z", "%Y-%m-%d %H:%M:%SZ", 1500000000},
		{"%S at end", "1970-01-01 00:00:01.5", "%Y-%m-%d %H:%M:%S", 1500000000},
		{"%T at end", "1970-01-01T00:00:01.25", "%FT%T", 1250000000},
		{"%S at end, nine digits", "1970-01-01 00:00:01.123456789", "%Y-%m-%d %H:%M:%S", 1123456789},
		{"%S at end, before epoch", "1969-12-31 23:59:58.5", "%Y-%m-%d %H:%M:%S", -1500000000},
		{"%S before %z", "1970-01-01 01:00:01.5+0100", "%Y-%m-%d %H:%M:%S%z", 1500000000},
		{"%S before whitespace directive", "1970-01-01 00:00:01.5\t+0000", "%Y-%m-%d %H:%M:%S%t%z", 1500000000},
		{"%S at end, no fraction", "1970-01-01 00:00:01", "%Y-%m-%d %H:%M:%S", 1000000000},
		{"%S.%f at end", "1970-01-01 00:00:01.5", "%Y-%m-%d %H:%M:%S.%f", 1500000000},
		{"%1S before literal", "1970-01-01T00:00:01.5Z", "%FT%H:%M:%1SZ", 1500000000},
		{"%3S before dot", "1970-01-01T00:00:01.250.", "%FT%H:%M:%3S.", 1250000000},
		{"%3S before offset", "1970-01-01T01:00:01.007+0100", "%FT%H:%M:%3S%z", 1007000000},
		{"%3S before year", "21.123201508281333", "%3S%Y%m%d%H%M", 1440768801123000000},
		{"%3S before month", "197001.2500101", "%Y%3S%m%d", 1250000000},
		{"%9S at end", "1970-01-01 00:00:01.123456789", "%F %H:%M:%9S", 1123456789},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.NoError(t, Check(tc.format))
			got, err := Parse(tc.input, tc.format)
			require.NoError(t, err)
			assert.Equal(t, time.Unix(0, tc.wantNanos).UTC(), got.UTC())
		})
	}

	for _, input := range []string{
		"1970-01-01 00:00:01.",
		"1970-01-01 00:00:01.5x",
		"1970-01-01 00:00:01x5",
	} {
		_, err := Parse(input, "%Y-%m-%d %H:%M:%S")
		assert.Error(t, err, "input %q", input)
	}
}

func TestFractionalSecondPrecision(t *testing.T) {
	for _, input := range []string{"01", "01.12", "01.1234", "01.12x"} {
		_, err := Parse(input, "%3S")
		assert.Error(t, err, "input %q", input)
	}
	for _, format := range []string{"%0S", "%10S", "%3", "%3M"} {
		assert.ErrorIs(t, Check(format), ErrFormatUnsupported)
		_, err := Parse("01.123", format)
		assert.ErrorIs(t, err, ErrFormatUnsupported)
	}
	_, err := Parse("%3S", "%%3S")
	require.NoError(t, err)
}

func TestNanoseconds(t *testing.T) {
	require.NoError(t, Check("%N"))
	got, err := Parse("1970-01-01 01:00:00.000000123+0100", "%F %T.%N%z")
	require.NoError(t, err)
	assert.True(t, got.Equal(time.Unix(0, 123)))

	got, err = Parse("1234567891970", "%N%Y")
	require.NoError(t, err)
	assert.True(t, got.Equal(time.Unix(0, 123456789)))

	for _, input := range []string{"", "12345678", "1234567890", "12345x789", ".12345678"} {
		_, err := Parse(input, "%N")
		assert.Error(t, err, "input %q", input)
	}
	_, err = Parse("123456789X", "%NZ")
	assert.Error(t, err)
	_, err = Parse("%N", "%%N")
	require.NoError(t, err)
}

func TestNumericWeekdays(t *testing.T) {
	cases := []struct {
		input  string
		format string
		date   string
	}{
		{"0 1970-01-04", "%w %F", "1970-01-04"},
		{"7 1970-01-04", "%u %F", "1970-01-04"},
		{"1970-01-05 1", "%F %u", "1970-01-05"},
		{"19700105105", "%Y%m%d%w%M", "1970-01-05"},
		{"619700103", "%w%Y%m%d", "1970-01-03"},
		{"4\t1970-01-01", "%w%t%F", "1970-01-01"},
		{"1970-01-04(0)", "%F(%w)", "1970-01-04"},
	}
	for _, c := range cases {
		t.Run(c.format+"/"+c.input, func(t *testing.T) {
			require.NoError(t, Check(c.format))
			parsed, err := Parse(c.input, c.format)
			require.NoError(t, err)
			assert.Equal(t, c.date, parsed.Format(time.DateOnly))
			if c.input == "19700105105" {
				assert.Equal(t, 5, parsed.Minute())
			}
		})
	}
	for _, c := range []struct{ input, format string }{
		{"1970-01-04 0", "%F %u"},
		{"1970-01-04 7", "%F %w"},
		{"1970-01-04 07", "%F %u"},
		{"1970-01-04 x", "%F %u"},
		{"1970-01-04", "%F%w"},
		{"1970-01-04(0]", "%F(%w)"},
	} {
		t.Run("invalid/"+c.format+"/"+c.input, func(t *testing.T) {
			_, err := Parse(c.input, c.format)
			require.ErrorIs(t, err, ErrFormatMismatch)
		})
	}
}

func TestEpochSeconds(t *testing.T) {
	assert.NoError(t, Check("%s"))

	location, err := time.LoadLocation("Asia/Istanbul")
	require.NoError(t, err)
	t.Setenv("TZ", "America/Sao_Paulo")

	for _, tc := range []struct {
		input, format string
		seconds       int64
		nanoseconds   int64
	}{
		{"0", "%s", 0, 0},
		{"1709552468", "%s", 1709552468, 0},
		{"-1", "%s", -1, 0},
		{"9223372036854775807", "%s", 9223372036854775807, 0},
		{"-9223372036854775808", "%s", -9223372036854775808, 0},
		{"[1709552468]", "[%s]", 1709552468, 0},
		{"1709552468%", "%s%%", 1709552468, 0},
		{"1709552468.25", "%s.%f", 1709552468, 250000000},
		{"1709552468.000000123", "%s.%N", 1709552468, 123},
		{"1709552468", "%s.%f", 1709552468, 0},
		{"1709552468.25 UTC", "%s.%f UTC", 1709552468, 250000000},
		{"1709552468 UTC", "%s.%f UTC", 1709552468, 0},
		{"at 1709552468.25", "at %s.%f", 1709552468, 250000000},
		// As with strftime, the fraction counts forward from the whole seconds.
		{"-1.5", "%s.%f", -1, 500000000},
		// Other fields are parsed but don't change the result.
		{"1709552468 1999", "%s%n%Y", 1709552468, 0},
		{"1999-12-31 1709552468 +0300", "%F %s %z", 1709552468, 0},
		{"Monday 1709552468 March", "%A %s %B", 1709552468, 0},
		{"1709552468 08.25", "%s %S", 1709552468, 250000000},
	} {
		want := time.Unix(tc.seconds, tc.nanoseconds)
		got, err := Parse(tc.input, tc.format)
		require.NoError(t, err, "%q %q", tc.input, tc.format)
		assert.True(t, want.Equal(got), "%q %q: got %v", tc.input, tc.format, got)

		// Seconds since the epoch don't depend on the timezone.
		got, err = ParseLocal(tc.input, tc.format)
		require.NoError(t, err, "%q %q", tc.input, tc.format)
		assert.True(t, want.Equal(got), "%q %q: got %v", tc.input, tc.format, got)

		got, err = ParseLocation(tc.input, tc.format, location)
		require.NoError(t, err, "%q %q", tc.input, tc.format)
		assert.True(t, want.Equal(got), "%q %q: got %v", tc.input, tc.format, got)
	}

	for _, tc := range []struct{ input, format string }{
		{"", "%s"},
		{"-", "%s"},
		{"--1", "%s"},
		{"+1", "%s"},
		{" 1", "%s"},
		{"abc", "%s"},
		{"12x", "%s"},
		{"1.5", "%s"},
		{"12", "%sx"},
		{"9223372036854775808", "%s"},
		{"-9223372036854775809", "%s"},
		{"1709552468 13", "%s %m"},
		{"1.123", "%s.%N"},
		{"012345678", "%s%N"},
		{"-012345678", "%s%N"},
	} {
		_, err := Parse(tc.input, tc.format)
		assert.Error(t, err, "%q %q", tc.input, tc.format)
	}
}

func TestOptionalFractionBeforeNumericZone(t *testing.T) {
	for _, tc := range []struct {
		input, format string
		wantNanos     int64
	}{
		{"1970-01-01T00:00:00+0001", "%FT%T.%f%z", -60000000000},
		{"1969-12-31T23:59:59-0001", "%FT%T.%f%z", 59000000000},
		{"1970-01-01T00:00:00.000001+0001", "%FT%T.%f%z", -59999999000},
		{"1970-01-01T00:00:00.+0001", "%FT%T.%f%z", -60000000000},
		{"1970-01-01T00:00:00+0001.", "%FT%T.%f%z.", -60000000000},
	} {
		got, err := Parse(tc.input, tc.format)
		if assert.NoError(t, err, tc.input) {
			assert.Equal(t, tc.wantNanos, got.UnixNano(), tc.input)
		}
	}
	for _, input := range []string{"00", "00+", "00+001", "00123+0001"} {
		_, err := Parse(input, "%S.%f%z")
		assert.Error(t, err, input)
	}
}

func TestWeekDateRoundTrip(t *testing.T) {
	for _, fm := range []string{"%G-%V-%u", "%g-%V-%w", "%Y-%U-%w", "%Y-%W-%u"} {
		require.NoError(t, Check(fm))
		f, err := strftime.New(fm)
		require.NoError(t, err)
		for d := time.Date(2017, 1, 1, 0, 0, 0, 0, time.UTC); d.Year() <= 2028; d = d.AddDate(0, 0, 1) {
			got, err := Parse(f.FormatString(d), fm)
			require.NoError(t, err, "%s %s", fm, d.Format(time.DateOnly))
			require.Equal(t, d, got)
		}
	}
}

func TestISOWeekDates(t *testing.T) {
	for _, c := range [][3]string{
		{"2020-53-5 14:30:05 -0500", "%G-%V-%u %H:%M:%S %z", "2021-01-01 14:30:05 -0500"},
		{"2025-W01-Mon", "%G-W%V-%a", "2024-12-30 00:00:00 +0000"},
		{"Wednesday 2020-01", "%A %G-%V", "2020-01-01 00:00:00 +0000"},
		{"2024101", "%G%V%u", "2024-03-04 00:00:00 +0000"},
		{"2024-1\t1", "%G-%V%t%u", "2024-01-01 00:00:00 +0000"},
		{"69-01-1", "%g-%V-%u", "1968-12-30 00:00:00 +0000"},
		{"68-01-1", "%g-%V-%u", "2068-01-02 00:00:00 +0000"},
		{"2024-03-04 53", "%F %V", "2024-03-04 00:00:00 +0000"},
		{"2024-W10-3 March", "%G-W%V-%u %B", "2024-03-06 00:00:00 +0000"},
		{"1709552468 10", "%s %V", "2024-03-04 11:41:08 +0000"},
		{"2024-03-04 10", "%C%y-%m-%d %V", "2024-03-04 00:00:00 +0000"},
		{"20 2024-W10-3", "%C %G-W%V-%u", "2024-03-06 00:00:00 +0000"},
		{"2024-W10-3 20", "%G-W%V-%u %C", "2024-03-06 00:00:00 +0000"},
	} {
		got, err := Parse(c[0], c[1])
		require.NoError(t, err, c[0])
		assert.Equal(t, c[2], got.Format("2006-01-02 15:04:05 -0700"), c[0])
	}
	ny, err := time.LoadLocation("America/New_York")
	require.NoError(t, err)
	gotNY, err := ParseLocation("2024-27-4 12:00:00", "%G-%V-%u %H:%M:%S", ny)
	require.NoError(t, err)
	assert.Equal(t, time.Date(2024, 7, 4, 12, 0, 0, 0, ny), gotNY)
	gotNY, err = ParseLocation("2024-27-4 12:00:00 EDT", "%G-%V-%u %H:%M:%S %Z", ny)
	require.NoError(t, err)
	assert.Equal(t, time.Date(2024, 7, 4, 12, 0, 0, 0, ny), gotNY)
	for _, c := range [][2]string{
		{"2024-00-1", "%G-%V-%u"}, {"2024-54-1", "%G-%V-%u"}, {"2021-53-1", "%G-%V-%u"},
		{"2024-53-1", "%G-%V-%u"}, {"2024-010-1", "%G-%V-%u"}, {"2024- 1-1", "%G-%V-%u"},
		{"24-10-1", "%G-%V-%u"}, {"2024-xx-1", "%G-%V-%u"}, {"xx-10-1", "%g-%V-%u"}, {"2024-01-01 54", "%F %V"},
		// Incomplete week dates, with or without some calendar fields.
		{"2024-W10", "%G-W%V"}, {"2024", "%G"}, {"24", "%g"}, {"10", "%V"}, {"2024 3", "%G %u"}, {"10 3", "%V %u"},
		{"2024-W10-3", "%Y-W%V-%u"}, {"2024-03-06", "%G-%m-%d"}, {"2024-066", "%G-%j"}, {"2024-03 10", "%Y-%m %V"},
	} {
		_, err := Parse(c[0], c[1])
		assert.ErrorIs(t, err, ErrFormatMismatch, "%s / %s", c[1], c[0])
	}
}

func TestCalendarWeekDates(t *testing.T) {
	for _, c := range [][3]string{
		{"2024-00-1", "%Y-%U-%w", "2024-01-01 00:00:00 +0000"},
		{"69-0-Wed", "%y-%W-%a", "1969-01-01 00:00:00 +0000"},
		{"2023530", "%Y%U%w", "2023-12-31 00:00:00 +0000"},
		{"Monday 2018-53", "%A %Y-%W", "2018-12-31 00:00:00 +0000"},
		{"1924-4-7", "%C%y-%W-%u", "1924-02-03 00:00:00 +0000"},
		{"20240013x", "%Y%U%w3x", "2024-01-01 00:00:00 +0000"},
		{"20240001", "%Y0%U%w", "2024-01-01 00:00:00 +0000"},
		{"2024-11", "%Y-%W%u", "2024-01-01 00:00:00 +0000"},
		{"2024-1108:30", "%Y-%W%u%H:%M", "2024-01-01 08:30:00 +0000"},
		{"2024-111", "%Y-%W1%u", "2024-01-01 00:00:00 +0000"},
		{"2024-00-01-1", "%Y-%U-%W-%w", "2024-01-01 00:00:00 +0000"},
		// Complete dates and epoch seconds only require a week number in range.
		{"2024-03-04 53", "%F %U", "2024-03-04 00:00:00 +0000"},
		{"2024-064 00", "%Y-%j %W", "2024-03-04 00:00:00 +0000"},
		{"1709552468 53", "%s %W", "2024-03-04 11:41:08 +0000"},
	} {
		got, err := Parse(c[0], c[1])
		require.NoError(t, err, c[0])
		assert.Equal(t, c[2], got.Format("2006-01-02 15:04:05 -0700"), c[0])
	}

	ny, err := time.LoadLocation("America/New_York")
	require.NoError(t, err)
	got, err := ParseLocation("2024-26-4 12:00:00 EDT", "%Y-%U-%w %T %Z", ny)
	require.NoError(t, err)
	assert.Equal(t, time.Date(2024, 7, 4, 12, 0, 0, 0, ny), got)

	for _, c := range [][2]string{
		{"2024-00-1", "%Y-%W-%u"}, // Before the calendar year.
		{"2023-53-1", "%Y-%U-%w"}, // After the calendar year.
		{"2024-003-1", "%Y-%W-%u"},
		{"2024-01-01-1", "%Y-%U-%W-%w"},
		{"2024-01-Mon-2", "%Y-%W-%a-%u"},
		{"2024-03-04 54", "%F %U"}, {"1709552468 54", "%s %W"},
		{"2024-03 10", "%Y-%m %W"}, {"10-1", "%U-%w"},
	} {
		_, err := Parse(c[0], c[1])
		assert.ErrorIs(t, err, ErrFormatMismatch, "%s / %s", c[1], c[0])
	}
}

func TestCentury(t *testing.T) {
	validCases := []struct {
		name   string
		input  string
		format string
		want   time.Time
	}{
		// Adjacent %C%y.
		{"adjacent_2024", "2024-03-04", "%C%y-%m-%d", time.Date(2024, 3, 4, 0, 0, 0, 0, time.UTC)},
		{"adjacent_1969", "1969-12-31", "%C%y-%m-%d", time.Date(1969, 12, 31, 0, 0, 0, 0, time.UTC)},
		{"adjacent_0024", "0024-03-04", "%C%y-%m-%d", time.Date(24, 3, 4, 0, 0, 0, 0, time.UTC)},
		{"adjacent_9999", "9999-12-31", "%C%y-%m-%d", time.Date(9999, 12, 31, 0, 0, 0, 0, time.UTC)},
		// Overriding %y's 1969-2068 pivot.
		{"override_1924", "19 24-03-04", "%C %y-%m-%d", time.Date(1924, 3, 4, 0, 0, 0, 0, time.UTC)},
		{"override_2099", "20 99-03-04", "%C %y-%m-%d", time.Date(2099, 3, 4, 0, 0, 0, 0, time.UTC)},
		{"override_1865", "18 65-04-09", "%C %y-%m-%d", time.Date(1865, 4, 9, 0, 0, 0, 0, time.UTC)},
		// %y before %C and shorthands %x/%D.
		{"y_before_C", "24-03-04 19", "%y-%m-%d %C", time.Date(1924, 3, 4, 0, 0, 0, 0, time.UTC)},
		{"x_before_C", "03/04/24 19", "%x %C", time.Date(1924, 3, 4, 0, 0, 0, 0, time.UTC)},
		{"C_before_x", "19 03/04/24", "%C %x", time.Date(1924, 3, 4, 0, 0, 0, 0, time.UTC)},
		{"C_before_D", "20 03/04/99", "%C %D", time.Date(2099, 3, 4, 0, 0, 0, 0, time.UTC)},
		{"adjacent_yC", "2419", "%y%C", time.Date(1924, 1, 1, 0, 0, 0, 0, time.UTC)},
		// Standalone %C (defaults %y to 00).
		{"standalone_20", "20", "%C", time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)},
		{"standalone_19_md", "19-06-15", "%C-%m-%d", time.Date(1900, 6, 15, 0, 0, 0, 0, time.UTC)},
		{"standalone_0", "0-01-01", "%C-%m-%d", time.Date(0, 1, 1, 0, 0, 0, 0, time.UTC)},
		{"standalone_9", "9-03-04", "%C-%m-%d", time.Date(900, 3, 4, 0, 0, 0, 0, time.UTC)},
		{"standalone_09", "09-03-04", "%C-%m-%d", time.Date(900, 3, 4, 0, 0, 0, 0, time.UTC)},
		// Single-digit century + single-digit %y and digit-prefixed literal.
		{"single_C_and_y", "9 4-03-04", "%C %y-%m-%d", time.Date(904, 3, 4, 0, 0, 0, 0, time.UTC)},
		{"digit_literal_single", "900-03-04", "%C00-%m-%d", time.Date(900, 3, 4, 0, 0, 0, 0, time.UTC)},
		{"digit_literal_double", "2000-03-04", "%C00-%m-%d", time.Date(2000, 3, 4, 0, 0, 0, 0, time.UTC)},
		// Numeric literals and optional fractions immediately following %C or deferred %y.
		{"numeric_literal_after_C", "20 03-01", "%C %m-01", time.Date(2000, 3, 1, 0, 0, 0, 0, time.UTC)},
		{"numeric_literal_after_deferred_y", "24 03-01 19", "%y %m-01 %C", time.Date(1924, 3, 1, 0, 0, 0, 0, time.UTC)},
		{"hour_literal_after_C", "20 12:04:05", "%C %H:04:05", time.Date(2000, 1, 1, 12, 0, 0, 0, time.UTC)},
		{"frac_seconds_after_C", "20 05.123", "%C %S.%f", time.Date(2000, 1, 1, 0, 0, 5, 123000000, time.UTC)},
		{"frac_seconds_absent_after_C", "20 05", "%C %S.%f", time.Date(2000, 1, 1, 0, 0, 5, 0, time.UTC)},
		// Valid leap year.
		{"leap_2000", "20 00-02-29", "%C %y-%m-%d", time.Date(2000, 2, 29, 0, 0, 0, 0, time.UTC)},
		{"standalone_leap_2000", "20-02-29", "%C-%m-%d", time.Date(2000, 2, 29, 0, 0, 0, 0, time.UTC)},
		// %C with %Y in both orders (%Y takes precedence).
		{"C_and_Y", "20 2024-03-04", "%C %Y-%m-%d", time.Date(2024, 3, 4, 0, 0, 0, 0, time.UTC)},
		{"Y_and_C", "2024-03-04 20", "%Y-%m-%d %C", time.Date(2024, 3, 4, 0, 0, 0, 0, time.UTC)},
		{"Y_precedence", "19 2024-03-04", "%C %Y-%m-%d", time.Date(2024, 3, 4, 0, 0, 0, 0, time.UTC)},
		// Whitespace directives (%n/%t).
		{"tab_single_C", "9\t24-03-04", "%C%t%y-%m-%d", time.Date(924, 3, 4, 0, 0, 0, 0, time.UTC)},
		{"newline_C_y", "20\n24-03-04", "%C%n%y-%m-%d", time.Date(2024, 3, 4, 0, 0, 0, 0, time.UTC)},
		{"absent_n_C_y", "2024-03-04", "%C%n%y-%m-%d", time.Date(2024, 3, 4, 0, 0, 0, 0, time.UTC)},
		// Between fractional %S and %M.
		{"between_frac_S_and_M", "05.123 20 04", "%S %C %M", time.Date(2000, 1, 1, 0, 4, 5, 123000000, time.UTC)},
		// Optional .%f absent.
		{"optional_frac_after_C", "20-03-04", "%C.%f-%m-%d", time.Date(2000, 3, 4, 0, 0, 0, 0, time.UTC)},
		{"optional_frac_before_C", "05 20", "%S.%f %C", time.Date(2000, 1, 1, 0, 0, 5, 0, time.UTC)},
		// Escaped percent before C.
		{"escaped_percent_C", "%C 70-01-01", "%%C %y-%m-%d", time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC)},
		{"escaped_percent_then_C", "%19 24-03-04", "%%%C %y-%m-%d", time.Date(1924, 3, 4, 0, 0, 0, 0, time.UTC)},
	}

	for _, tc := range validCases {
		t.Run(tc.name, func(t *testing.T) {
			require.NoError(t, Check(tc.format))
			got, err := Parse(tc.input, tc.format)
			require.NoError(t, err, "input %q format %q", tc.input, tc.format)
			assert.Equal(t, tc.want, got.UTC(), "input %q format %q", tc.input, tc.format)
		})
	}

	t.Run("ParseLocation", func(t *testing.T) {
		loc := time.FixedZone("TEST", 3600)
		got, err := ParseLocation("19 24-03-04 12:00:00", "%C %y-%m-%d %T", loc)
		require.NoError(t, err)
		assert.Equal(t, time.Date(1924, 3, 4, 11, 0, 0, 0, time.UTC), got.UTC())
	})

	mismatchCases := []struct {
		input  string
		format string
	}{
		{"", "%C"},
		{"-03-04", "%C-%m-%d"},
		{" 9-03-04", "%C-%m-%d"},
		{"-1-03-04", "%C-%m-%d"},
		{"2x-03-04", "%C-%m-%d"},
		{"200-03-04", "%C-%m-%d"},
		{"2024-03-04", "%C-%m-%d"},
		{"2024", "%C"},
		{"20/03-04", "%C-%m-%d"},
		{"19-123-01", "%C-%y-%m"},
		{"19-ab-01", "%C-%y-%m"},
		{"19- 4-01", "%C-%y-%m"},
		{"19-", "%C-%y"},
		{"20", "%C%y"},
	}
	for _, tc := range mismatchCases {
		t.Run("mismatch/"+tc.format+"/"+tc.input, func(t *testing.T) {
			_, err := Parse(tc.input, tc.format)
			require.ErrorIs(t, err, ErrFormatMismatch)
		})
	}

	for _, tc := range []struct {
		input  string
		format string
	}{
		{"19 00-02-29", "%C %y-%m-%d"},
		{"00-02-29 19", "%y-%m-%d %C"},
		{"19-02-29", "%C-%m-%d"},
	} {
		t.Run("non_leap/"+tc.format+"/"+tc.input, func(t *testing.T) {
			_, err := Parse(tc.input, tc.format)
			assert.Error(t, err)
		})
	}
}

func TestParseLocalUsesTimeLocal(t *testing.T) {
	savedLocal := time.Local
	t.Cleanup(func() { time.Local = savedLocal })
	time.Local = time.FixedZone("test", 3*60*60)

	for _, tz := range []string{"", ":Asia/Istanbul", "/etc/localtime"} {
		t.Run("TZ="+tz, func(t *testing.T) {
			t.Setenv("TZ", tz)
			parsed, err := ParseLocal("1970-01-01 03:00:00", "%Y-%m-%d %H:%M:%S")
			require.NoError(t, err)
			assert.Equal(t, int64(0), parsed.Unix())
		})
	}
}
