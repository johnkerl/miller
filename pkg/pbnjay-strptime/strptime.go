/*
Copyright (c) 2013 Jeremy Jay

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in
all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
THE SOFTWARE.
*/

// Package strptime provides a C-style strptime wrappers for time.Parse.
//
// It supports the following subset of format strings (stolen from python docs):
//     %a  Weekday as locale’s abbreviated name.
//     %A  Weekday as locale’s full name.
//     %d  Day of the month as a zero-padded decimal number.
//     %e  Day of the month as a space-padded decimal number.
//     %b  Month as locale’s abbreviated name.
//     %B  Month as locale’s full name.
//     %h  Month as locale’s abbreviated name (alias of %b).
//     %m  Month as a zero-padded decimal number.
//     %C  Century number (year / 100) as a decimal number (00-99).
//     %y  Year without century as a zero-padded decimal number.
//     %Y  Year with century as a decimal number.
//     %U  Week number (00-53), with Sunday as the first day of the week.
//     %W  Week number (00-53), with Monday as the first day of the week.
//     %H  Hour (24-hour clock) as a zero-padded decimal number.
//     %I  Hour (12-hour clock) as a zero-padded decimal number.
//     %k  Hour (24-hour clock) as a space-padded decimal number.
//     %l  Hour (12-hour clock) as a space-padded decimal number.
//     %p  Locale’s equivalent of either AM or PM.
//     %M  Minute as a zero-padded decimal number.
//     %S  Second as a zero-padded decimal number.
//     %1S through %9S  Second with exactly 1 through 9 fractional digits.
//     %f  Microsecond as a decimal number, zero-padded on the left. Supports mixed
//         modes: when format has ".%f", the literal "." and fractional digits are
//         optional (e.g. "2022-04-03 17:38:20 UTC", "2022-04-03 17:38:20. UTC", or
//         "2022-04-03 17:38:20.123 UTC" all parse with "%Y-%m-%d %H:%M:%S.%f UTC").
//     %N  Nanoseconds as exactly nine decimal digits.
//     %s  Integer seconds since the epoch, optionally negative. This sets the time by
//         itself: %f or %N adds a fraction, and other fields are parsed but not used.
//     %z  UTC offset in the form +HHMM or -HHMM.
//     %Z  Time zone name. UTC, EST, CST
//     %c  Locale’s date and time representation. Shorthand for "%a %b %e %H:%M:%S %Y".
//     %v  Shorthand for "%e-%b-%Y".
//     %x  Locale’s date representation. Shorthand for "%m/%d/%y".
//     %X  Locale’s time representation. Shorthand for "%H:%M:%S".
//     %%  A literal '%' character.
//
// BUG(pbnjay): If an unsupported specifier is used, it may NOT directly precede a
// supported specifier (i.e. there must be intervening text to match first)

// Local mods (johnkerl 2021-10-17): ParseTZ and strptime_tz supporting
// Miller's idiosyncrasies.

package strptime

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const _ignoreUnsupported = false

var _debug = os.Getenv("MLR_DEBUG_STRPTIME") != ""

// Parse accepts a percent-encoded strptime format string, converts it for use with
// time.Parse, and returns the resulting time.Time value. If non-date-related format
// text does not match within the string value, then ErrFormatMismatch will be returned.
// Errors from time.Parse are passed through untouched.
//
// If a unsupported format specifier is provided, it will be ignored and matching
// text will be skipped. To receive errors for unsupported formats, use ParseStrict or call Check.
func Parse(value, format string) (time.Time, error) {
	return strptime_tz(value, format, _ignoreUnsupported, false, nil)
}

// ParseLocal is like Parse except it uses time.Local, which lib.SetTZFromEnv sets from $TZ.
// This is for Miller.
func ParseLocal(value, format string) (time.Time, error) {
	return strptime_tz(value, format, _ignoreUnsupported, true, nil)
}

// ParseLocation is like Parse except it uses the specified location (timezone).
// This is for Miller.
func ParseLocation(value, format string, location *time.Location) (time.Time, error) {
	return strptime_tz(value, format, _ignoreUnsupported, true, location)
}

// Check verifies that format is a fully-supported strptime format string for this implementation.
// Not used by Miller.
func Check(format string) error {
	format = expandShorthands(format)

	for i := 0; i < len(format); i++ {
		if format[i] != '%' {
			continue
		}
		i++
		if i == len(format) {
			return ErrFormatUnsupported
		}
		if format[i] == '%' {
			continue
		}
		if fixedSecondsLayout(format[i:]) != "" {
			i++ // Skip the S after the precision.
			continue
		}
		c := int(format[i])
		if isWhitespaceDirective(c) {
			continue
		}
		if _, found := formatMap[c]; !found {
			return ErrFormatUnsupported
		}
	}

	return nil
}

func strptime_tz(
	strptimeInput, strptimeFormat string, ignoreUnsupported bool, useTZ bool, location *time.Location,
) (time.Time, error) {
	if _debug {
		fmt.Printf("================================================================ STRPTIME ENTER\n")
		fmt.Printf("strptimeInput    \"%s\"\n", strptimeInput)
		fmt.Printf("strptimeFormat   \"%s\"\n", strptimeFormat)
		defer fmt.Printf("================================================================ STRPTIME EXIT\n")
	}

	// E.g. re-write "%F" to "%Y-%m-%d".
	strptimeFormat = expandShorthands(strptimeFormat)
	hasCenturyDirective := hasDirective(strptimeFormat, 'C')
	hasCalendarWeekDirective := hasDirective(strptimeFormat, 'U') || hasDirective(strptimeFormat, 'W')
	hasCentury := false
	century := 0
	hasShortYear := false
	shortYear := 0
	hasFullYear := false
	if _debug {
		fmt.Printf("strptimeInput    \"%s\"\n", strptimeInput)
	}

	// The job of strptime is to map "format strings" like "%Y-%m-%d %H:%M:%S" to
	// Go-library "templates" like "2006 01 02 15 04 05".
	//
	// The way this works within pbnjay/strptime is to split the format string on "%", then walk
	// through and modify the input string as well.
	//
	// Example:
	// * strptime("2015-08-28T13:33:21Z", "%Y-%m-%dT%H:%M:%SZ")
	// * strptime input  "2015-08-28T13:33:21Z"
	// * strptime format "%Y-%m-%dT%H:%M:%SZ"
	// * go-lib input    "2015 08 28 13 33 21"
	// * go-lib template "2006 01 02 15 04 05"
	//
	// Note that since we split the strptime-style format string on "%", the first character in each
	// part is a format character like 'Y', 'm', etc -- except for the very start of the format
	// string which may have some prefix text before its very first percent sign.

	goLibInput := ""
	goLibTemplate := ""
	// inputIdx: index into strptimeInput (the date string). Format is walked via partsIndex.
	inputIdx := 0
	// %s has no Go-library template, so its value is kept here rather than in goLibInput.
	epochSeconds := int64(0)
	haveEpochSeconds := false
	firstComponent := true // no leading space before first component (avoids Go parse quirks)
	var hasYear, hasMonth, hasDay, hasYearDay, hasWeekday, hasISOYear, hasISOWeek bool
	var weekday time.Weekday
	weekdayConflict := false
	var isoYear, isoWeek int
	sundayWeek, mondayWeek := -1, -1
	weekConflict := false
	var yearLayout, yearInput string

	partsBetweenPercentSigns := strings.Split(strptimeFormat, "%")
	nparts := len(partsBetweenPercentSigns)
	for partsIndex := 0; partsIndex < nparts; /* increment in loop */ {
		partBetweenPercentSigns := partsBetweenPercentSigns[partsIndex]

		// A missing field can put the index past the end, e.g. the input "-" with "%Y-%m-%d".
		if inputIdx > len(strptimeInput) {
			return time.Time{}, ErrFormatMismatch
		}

		if _debug {
			fmt.Printf("\n")
			fmt.Printf("partsIndex %d:     \"%s\"\n", partsIndex, partBetweenPercentSigns)
		}
		if partsIndex == 0 {
			// Check for prefix text. It must be an exact match, e.g. with input "foo 2021" and
			// format "foo %Y", "foo " == "foo ". Or, if the format starts with a "%", we're
			// checking "" == "".
			if !strings.HasPrefix(strptimeInput[inputIdx:], partBetweenPercentSigns) {
				if _debug {
					fmt.Printf("\"%s\" does not start with \"%s\"\n",
						strptimeInput[inputIdx:], partBetweenPercentSigns,
					)
				}
				return time.Time{}, ErrFormatMismatch
			}
			inputIdx += len(partBetweenPercentSigns)
			partsIndex++
			continue
		}

		// Handle %% straight off, as this is a special case.
		if partBetweenPercentSigns == "" {
			if partsIndex+1 == nparts {
				return time.Time{}, ErrFormatUnsupported
			}
			if _debug {
				fmt.Printf("formatCode        '%c'\n", '%')
			}
			if !strings.HasPrefix(strptimeInput[inputIdx:], "%") {
				if _debug {
					fmt.Println("did not match %%")
				}
				return time.Time{}, ErrFormatMismatch
			}

			if _debug {
				fmt.Printf("templateComponent \"%s\"\n", "%")
				fmt.Printf("inputComponent    \"%s\"\n", "%")
			}

			inputIdx++
			// The next split part is literal text after the escaped percent, not a format code.
			if partsIndex+1 < nparts {
				literal := partsBetweenPercentSigns[partsIndex+1]
				if !strings.HasPrefix(strptimeInput[inputIdx:], literal) {
					return time.Time{}, ErrFormatMismatch
				}
				inputIdx += len(literal)
			}
			partsIndex += 2
			continue
		}

		// Since we split on '%', this is the format code
		formatCode := int(partBetweenPercentSigns[0])

		// POSIX %n and %t both match zero or more whitespace bytes. Consume
		// them here because Go's time layouts have no equivalent for them.
		if isWhitespaceDirective(formatCode) {
			remaining := strptimeInput[inputIdx:]
			literal := partBetweenPercentSigns[1:]
			spaceEnd := len(remaining) - len(strings.TrimLeft(remaining, strptimeWhitespace))
			// Leave room for any whitespace that belongs to the literal.
			for spaceEnd > 0 && !strings.HasPrefix(remaining[spaceEnd:], literal) {
				spaceEnd--
			}
			if !strings.HasPrefix(remaining[spaceEnd:], literal) {
				return time.Time{}, ErrFormatMismatch
			}
			inputIdx += spaceEnd + len(literal)
			// Keep adjacent fields separate even when this directive matched nothing.
			if !firstComponent {
				goLibInput += " "
				goLibTemplate += " "
			}
			partsIndex++
			continue
		}

		if formatCode == 'G' || formatCode == 'g' || formatCode == 'V' || formatCode == 'U' || formatCode == 'W' {
			literal := partBetweenPercentSigns[1:]
			remaining := strptimeInput[inputIdx:]
			next := ""
			if partsIndex+1 < nparts {
				next = partsBetweenPercentSigns[partsIndex+1]
			}
			n, val, ok := parseWeekField(formatCode, remaining, literal, next)
			if !ok {
				return time.Time{}, ErrFormatMismatch
			}
			switch formatCode {
			case 'U', 'W':
				week := &sundayWeek
				if formatCode == 'W' {
					week = &mondayWeek
				}
				weekConflict = weekConflict || (*week >= 0 && *week != val)
				*week = val
			case 'V':
				hasISOWeek, isoWeek = true, val
			case 'G', 'g':
				hasISOYear, isoYear = true, val
			}
			inputIdx += n + len(literal)
			if !firstComponent && !strings.HasSuffix(goLibTemplate, " ") {
				goLibInput += " "
				goLibTemplate += " "
			}
			partsIndex++
			continue
		}

		if layout := fixedSecondsLayout(partBetweenPercentSigns); layout != "" {
			remaining := strptimeInput[inputIdx:]
			literal := partBetweenPercentSigns[2:]
			if len(remaining) < len(layout) || !strings.HasPrefix(remaining[len(layout):], literal) {
				return time.Time{}, ErrFormatMismatch
			}
			// Separate the fraction from numeric layouts: in "%3S%Y", Go would
			// otherwise interpret the year as part of the fractional precision.
			goLibTemplate += layout + " "
			goLibInput += remaining[:len(layout)] + " "
			inputIdx += len(layout) + len(literal)
			firstComponent = false
			partsIndex++
			continue
		}

		// Check if the format code is supported, and map the strptime-style format code to the
		// Go-library (time.Parse) template component, e.g. 'Y' -> "2006".
		templateComponent, supported := formatMap[formatCode]
		if !supported && !ignoreUnsupported {
			if _debug {
				fmt.Printf("formatCode '%c' is unsupported\n", formatCode)
			}
			return time.Time{}, ErrFormatUnsupported
		}
		if _debug {
			fmt.Printf("formatCode        '%c'\n", formatCode)
			fmt.Printf("templateComponent \"%s\"\n", templateComponent)
		}

		// Check the intervening text between format strings, e.g. the ":" in "%Y:%m".  There may be
		// some edge cases where this isn't quite right but if that's the case you've got other
		// problems ...

		// Subtract 1 for the format code itself. E.g. with "%Y:%m", splitting on "%", one piece
		// is "Y:". sil is the length of the ":" part.
		sil := len(partBetweenPercentSigns) - 1
		interveningLen := sil
		nextIsWhitespace := partsIndex+1 < nparts &&
			len(partsBetweenPercentSigns[partsIndex+1]) > 0 &&
			isWhitespaceDirective(int(partsBetweenPercentSigns[partsIndex+1][0]))
		dotOptional := strings.HasSuffix(partBetweenPercentSigns, ".") && partsIndex+1 < nparts &&
			strings.HasPrefix(partsBetweenPercentSigns[partsIndex+1], "f")
		// Now sil becomes the offset of this part within the strptime-style input.
		if formatCode == 'u' || formatCode == 'w' || formatCode == 'N' {
			sil = 1
			if formatCode == 'N' {
				sil = len(templateComponent)
			}
			remaining := strptimeInput[inputIdx:]
			if len(remaining) < sil || !strings.HasPrefix(remaining[sil:], partBetweenPercentSigns[1:]) {
				return time.Time{}, ErrFormatMismatch
			}
		} else if formatCode == 'A' || formatCode == 'B' || formatCode == 's' {
			remaining := strptimeInput[inputIdx:]
			switch formatCode {
			case 'A':
				sil = fullNameLen(remaining, time.Sunday, time.Saturday)
			case 'B':
				sil = fullNameLen(remaining, time.January, time.December)
			case 's':
				sil = epochSecondsLen(remaining)
				// In %s%N, leave the last nine digits for the nanosecond field.
				if partBetweenPercentSigns == "s" && partsIndex+1 < nparts &&
					strings.HasPrefix(partsBetweenPercentSigns[partsIndex+1], "N") {
					sil -= len(formatMap['N'])
					if sil <= 0 {
						return time.Time{}, ErrFormatMismatch
					}
				}
			}
			if sil != -1 {
				literal := partBetweenPercentSigns[1:]
				if dotOptional && !strings.HasPrefix(remaining[sil:], literal) {
					// Skip the absent .%f and match the literals on either side of it.
					partsIndex++
					literal = strings.TrimSuffix(literal, ".") + partsBetweenPercentSigns[partsIndex][1:]
					interveningLen = len(literal)
				}
				if !strings.HasPrefix(remaining[sil:], literal) {
					sil = -1
				}
			}
		} else if formatCode == 'C' {
			remaining := strptimeInput[inputIdx:]
			literal := partBetweenPercentSigns[1:]
			sil = centuryLen(remaining, literal)
			if sil == -1 && dotOptional {
				// Skip the absent .%f and match the literals on either side of it.
				partsIndex++
				literal = strings.TrimSuffix(literal, ".") + partsBetweenPercentSigns[partsIndex][1:]
				interveningLen = len(literal)
				sil = centuryLen(remaining, literal)
			}
		} else if sil > 0 {
			if formatCode == 'e' || formatCode == 'k' || formatCode == 'l' {
				// The leading pad can look like the separator in "%e %T" or "%l %p".
				// Consume the number before checking the trailing literal.
				sil = spacePaddedNumberLen(strptimeInput[inputIdx:])
				if sil != -1 && !strings.HasPrefix(strptimeInput[inputIdx+sil:], partBetweenPercentSigns[1:]) {
					sil = -1
				}
			} else {
				literal := partBetweenPercentSigns[1:]
				remaining := strptimeInput[inputIdx:]
				sil = strings.Index(remaining, literal)
				if hasCalendarWeekDirective && (formatCode == 'Y' || formatCode == 'y') {
					// Prefer the full year if a digit literal also matches inside it.
					width := len(templateComponent)
					if sil >= 0 && sil < width && width <= len(remaining) &&
						strings.HasPrefix(remaining[width:], literal) &&
						strings.TrimLeft(remaining[:width], "0123456789") == "" {
						sil = width
					}
				}
				// Optional ".%f" (mixed modes): when format has ".%f" and next format code is 'f',
				// the literal "." may be absent (e.g. "2022-04-03 17:38:20 UTC" vs "2022-04-03 17:38:20.123 UTC").
				if dotOptional {
					// In %S.%f%z the offset sign ends whole seconds when the
					// fraction is absent. A later dot may belong to a literal.
					if partBetweenPercentSigns == "S." && partsIndex+2 < nparts &&
						partsBetweenPercentSigns[partsIndex+1] == "f" &&
						strings.HasPrefix(partsBetweenPercentSigns[partsIndex+2], "z") {
						sign := strings.IndexAny(remaining, "+-")
						if sign > 0 && sign <= len(templateComponent) && (sil < 0 || sign < sil) {
							sil = sign
							interveningLen = 0
						}
					}
					if sil == -1 {
						// Try without the dot: find the first char of the literal after %f
						if partsIndex+1 < nparts {
							nextPart := partsBetweenPercentSigns[partsIndex+1]
							if len(nextPart) == 1 && partsIndex+2 < nparts &&
								len(partsBetweenPercentSigns[partsIndex+2]) > 0 &&
								isWhitespaceDirective(int(partsBetweenPercentSigns[partsIndex+2][0])) &&
								literal == "." && formatCode == 'S' {
								// No literal follows the optional fraction: consume only the
								// seconds, leaving the following whitespace/field untouched.
								for sil = 0; sil < min(len(templateComponent), len(strptimeInput)-inputIdx); sil++ {
									b := strptimeInput[inputIdx+sil]
									if b < '0' || b > '9' {
										break
									}
								}
								if sil == 0 {
									return time.Time{}, ErrFormatMismatch
								}
								interveningLen = 0
							} else if len(nextPart) > 1 {
								fallbackSearch := string(nextPart[1])
								sil = strings.Index(strptimeInput[inputIdx:], fallbackSearch)
								if sil != -1 {
									interveningLen = 0
								}
							} else {
								sil = len(strptimeInput) - inputIdx
								interveningLen = 0
							}
						}
					}
				}
			}
		}
		if sil == -1 {
			if _debug {
				fmt.Printf("format/template mismatch 1\n")
			}
			return time.Time{}, ErrFormatMismatch
		}
		if _debug {
			fmt.Printf("inputComponent    \"%s\"\n", strptimeInput[inputIdx:inputIdx+sil])
		}

		fracHasDigits := true // for non-%f format codes, unused
		if supported {
			// Accumulate the go-lib style template and input strings.
			if sil == 0 { // No intervening text, e.g. "%Y%m%d"
				switch formatCode {
				case 'f':
					// %f is optional decimal point + 0-6 digit runes (microseconds).
					// Supports mixed modes: no fraction ("20 UTC"), dot only ("20. UTC"), or digits ("20.123 UTC").
					// Do not consume the rest of the string so that %f%z works:
					// e.g. ".160001+0100" -> %f takes ".160001", %z takes "+0100".
					sil, fracHasDigits = parseFracLen(strptimeInput[inputIdx:])
				case 'e', 'k', 'l':
					sil = spacePaddedNumberLen(strptimeInput[inputIdx:])
					if sil == -1 {
						if _debug {
							fmt.Printf("format/template mismatch 2\n")
						}
						return time.Time{}, ErrFormatMismatch
					}
				default:
					want := len(templateComponent)
					remaining := len(strptimeInput) - inputIdx
					if remaining == 0 {
						if _debug {
							fmt.Printf("format/template mismatch 2\n")
						}
						return time.Time{}, ErrFormatMismatch
					}
					// Allow single-digit at end of string (e.g. "1989-1-2" for %Y-%m-%d); we zero-pad when building.
					sil = min(want, remaining)
					if nextIsWhitespace {
						if boundary := strings.IndexAny(strptimeInput[inputIdx:inputIdx+sil], strptimeWhitespace); boundary >= 0 {
							if boundary == 0 {
								return time.Time{}, ErrFormatMismatch
							}
							sil = boundary
						}
					}
					// %S accepts fractional seconds when a literal follows it, since the
					// whole field goes to time.Parse. Do the same when nothing follows it.
					nextIsFrac := partsIndex+1 < nparts &&
						strings.HasPrefix(partsBetweenPercentSigns[partsIndex+1], "f")
					if formatCode == 'S' && sil == want && !nextIsFrac {
						sil += fracSecondsLen(strptimeInput[inputIdx+sil:])
					}
				}
			}

			if formatCode == 'C' || (formatCode == 'y' && hasCenturyDirective) {
				val, ok := parseTwoDigitInt(strptimeInput[inputIdx : inputIdx+sil])
				if !ok {
					return time.Time{}, ErrFormatMismatch
				}
				if formatCode == 'C' {
					century = val
					hasCentury = true
				} else {
					shortYear = val
					hasShortYear = true
				}
				// Keep adjacent fields separate since %C (with %y) is emitted as a full year after the loop.
				if !firstComponent && !strings.HasSuffix(goLibTemplate, " ") {
					goLibInput += " "
					goLibTemplate += " "
				}
				inputIdx += interveningLen + sil
				partsIndex++
				continue
			}

			// Use the format's literal as separator after each value (e.g. "/" for %m/%d/%Y) so Go parses unambiguously.
			sep := partBetweenPercentSigns[1:]
			if hasCalendarWeekDirective && sep != "" {
				switch formatCode {
				case 'Y', 'y', 'a', 'A', 'u', 'w':
					// Check the literal even if the field width fell back to the layout width.
					if !dotOptional && !strings.HasPrefix(strptimeInput[inputIdx+sil:], sep) {
						return time.Time{}, ErrFormatMismatch
					}
					// Don't let Go interpret a matched literal (e.g. "3x") as a time field.
					sep = " "
				}
			}
			if firstComponent {
				sep = ""
				firstComponent = false
			}
			if formatCode == 'f' {
				if sil > 0 {
					// Check fracHasDigits for intervening-text case (when parseFracLen wasn't called)
					fracVal := strptimeInput[inputIdx : inputIdx+sil]
					fracHasDigits = false
					for _, c := range fracVal {
						if c >= '0' && c <= '9' {
							fracHasDigits = true
							break
						}
					}
				}
				if sil > 0 {
					fracVal := strptimeInput[inputIdx : inputIdx+sil]
					goLibTemplate += "." + templateComponent
					if fracHasDigits {
						if fracVal[0] == '.' {
							goLibInput += fracVal
						} else {
							goLibInput += "." + fracVal
						}
					} else {
						goLibInput += ".0" // dot only: treat as zero fractional seconds
					}
				}
				// sil==0: no fraction, add nothing
			} else if formatCode == 'N' {
				// Go needs a decimal point and a boundary before any following numeric layout.
				goLibTemplate += "." + templateComponent + " "
				goLibInput += "." + strptimeInput[inputIdx:inputIdx+sil] + " "
			} else if formatCode == 'u' || formatCode == 'w' {
				// Match Go's weekday-name behavior: parse it, but derive the date
				// from the calendar fields rather than the weekday.
				digit := strptimeInput[inputIdx]
				if !validNumericWeekday(formatCode, digit) {
					return time.Time{}, ErrFormatMismatch
				}
				day := time.Weekday((digit - '0') % 7)
				weekdayConflict = weekdayConflict || (hasWeekday && weekday != day)
				hasWeekday, weekday = true, day
				goLibTemplate += templateComponent + sep
				goLibInput += day.String()[:3] + sep
			} else if formatCode == 's' {
				var err error
				epochSeconds, err = strconv.ParseInt(strptimeInput[inputIdx:inputIdx+sil], 10, 64)
				if err != nil {
					return time.Time{}, ErrFormatMismatch
				}
				haveEpochSeconds = true
				goLibTemplate += sep
				goLibInput += sep
			} else if formatCode == 'p' {
				goLibTemplate += templateComponent + sep
				goLibInput += strings.ToUpper(strptimeInput[inputIdx:inputIdx+sil]) + sep
			} else {
				if formatCode == 'Y' {
					hasFullYear = true
				}
				comp := strptimeInput[inputIdx : inputIdx+sil]
				if formatCode == 'k' || formatCode == 'l' {
					// Go's hour layouts accept digits but have no space-padding form.
					comp = strings.TrimPrefix(comp, " ")
				}
				// Zero-pad numeric fields so single-digit input works (e.g. "1/07/2022" for %d/%m/%Y).
				comp = zeroPadLeft(comp, len(templateComponent))
				switch formatCode {
				case 'Y', 'y':
					hasYear = true
					yearLayout, yearInput = templateComponent, comp
				case 'm', 'b', 'B', 'h':
					hasMonth = true
				case 'd', 'e':
					hasDay = true
				case 'j':
					hasYearDay = true
				case 'a', 'A':
					day, ok := parseWeekdayName(comp, formatCode == 'A')
					weekdayConflict = weekdayConflict || (ok && hasWeekday && weekday != day)
					weekday, hasWeekday = day, ok
				}
				if formatCode == 'l' && comp == "00" {
					return time.Time{}, ErrFormatMismatch
				}
				goLibTemplate += templateComponent + sep
				goLibInput += comp + sep
			}
		}

		if !supported && sil == 0 {
			// Ignore to the end of the string
			inputIdx = len(strptimeInput)
		} else {
			inputIdx += interveningLen + sil
		}
		partsIndex++
	}

	if inputIdx < len(strptimeInput) {
		if _debug {
			fmt.Printf("Extra text on end of strptimeInput\n")
		}
		return time.Time{}, ErrFormatMismatch
	}

	// Resolve week dates before time.Parse so timezone rules apply to the resulting date.
	// A complete calendar date or %s takes precedence over week fields.
	hasCalendarDate := (hasYear || hasCentury) && (hasYearDay || (hasMonth && hasDay))
	centuryYear := century*100 + shortYear
	var weekDate time.Time
	hasWeekDate := false
	if (hasISOYear || hasISOWeek) && !hasCalendarDate && !haveEpochSeconds {
		if !hasISOYear || !hasISOWeek || !hasWeekday {
			return time.Time{}, ErrFormatMismatch
		}
		jan4 := time.Date(isoYear, time.January, 4, 0, 0, 0, 0, time.UTC)
		week1Mon := jan4.AddDate(0, 0, -((int(jan4.Weekday()) + 6) % 7))
		date := week1Mon.AddDate(0, 0, (isoWeek-1)*7+(int(weekday)+6)%7)
		if y, w := date.ISOWeek(); y != isoYear || w != isoWeek {
			return time.Time{}, ErrFormatMismatch
		}
		weekDate, hasWeekDate = date, true
	}

	if (sundayWeek >= 0 || mondayWeek >= 0) && !hasCalendarDate && !haveEpochSeconds {
		if (!hasYear && !hasShortYear) || !hasWeekday || weekdayConflict || weekConflict {
			return time.Time{}, ErrFormatMismatch
		}
		year := centuryYear
		if hasYear {
			parsed, err := time.ParseInLocation(yearLayout, yearInput, time.UTC)
			if err != nil {
				return time.Time{}, ErrFormatMismatch
			}
			year = parsed.Year()
		}
		jan1 := time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC)
		for start, week := range [...]int{sundayWeek, mondayWeek} {
			if week < 0 {
				continue
			}
			first := (start - int(jan1.Weekday()) + 7) % 7
			day := (int(weekday) - start + 7) % 7
			date := jan1.AddDate(0, 0, first+(week-1)*7+day)
			if date.Year() != year || (hasWeekDate && date != weekDate) {
				return time.Time{}, ErrFormatMismatch
			}
			weekDate, hasWeekDate = date, true
		}
	}

	if hasWeekDate {
		goLibTemplate += " 2006-01-02"
		goLibInput += weekDate.Format(" 2006-01-02")
	} else if hasCentury && !hasFullYear {
		if goLibTemplate != "" && !strings.HasSuffix(goLibTemplate, " ") {
			goLibTemplate += " "
			goLibInput += " "
		}
		goLibTemplate += "2006"
		goLibInput += fmt.Sprintf("%04d", centuryYear)
	}

	if _debug {
		fmt.Printf("goLibInput        \"%s\"\n", goLibInput)
		fmt.Printf("goLibTemplate     \"%s\"\n", goLibTemplate)
	}

	if haveEpochSeconds {
		// The timezone doesn't affect %s. Parse the other fields to validate them, and to get any fraction.
		t, err := time.ParseInLocation(goLibTemplate, goLibInput, time.UTC)
		if err != nil {
			return time.Time{}, err
		}
		return time.Unix(epochSeconds, int64(t.Nanosecond())).UTC(), nil
	}

	// Now call the Go time library with template and input formatted the way it wants.
	if useTZ {
		if location == nil {
			location = time.Local
		}
		return time.ParseInLocation(goLibTemplate, goLibInput, location)
	} else {
		// Parse in UTC so strptime (without _local) is deterministic and matches docs.
		return time.ParseInLocation(goLibTemplate, goLibInput, time.UTC)
	}
}

const strptimeWhitespace = " \t\n\v\f\r"

func isWhitespaceDirective(code int) bool {
	return code == 'n' || code == 't'
}

func validNumericWeekday(code int, digit byte) bool {
	switch code {
	case 'u':
		return digit >= '1' && digit <= '7'
	case 'w':
		return digit >= '0' && digit <= '6'
	default:
		return false
	}
}

func parseWeekField(code int, s, literal, next string) (int, int, bool) {
	minLen, maxLen := 4, 4
	switch code {
	case 'g':
		minLen, maxLen = 2, 2
	case 'V', 'U', 'W':
		minLen, maxLen = 1, 2
	}
	for n := min(maxLen, len(s)); n >= minLen; n-- {
		if !strings.HasPrefix(s[n:], literal) {
			continue
		}
		val := 0
		for i := range n {
			if s[i] < '0' || s[i] > '9' {
				val = -1
				break
			}
			val = val*10 + int(s[i]-'0')
		}
		if val >= 0 {
			if code == 'V' {
				return n, val, val >= 1 && val <= 53
			}
			if code == 'U' || code == 'W' {
				if next != "" && (next[0] == 'u' || next[0] == 'w') {
					weekday := s[n+len(literal):]
					if weekday == "" || !validNumericWeekday(int(next[0]), weekday[0]) ||
						!strings.HasPrefix(weekday[1:], next[1:]) {
						continue
					}
				}
				return n, val, val <= 53
			}
			if code == 'g' && val < 69 {
				val += 2000
			} else if code == 'g' {
				val += 1900
			}
			return n, val, true
		}
	}
	return 0, 0, false
}

func parseWeekdayName(s string, full bool) (time.Weekday, bool) {
	for d := time.Sunday; d <= time.Saturday; d++ {
		if (full && strings.EqualFold(s, d.String())) || (!full && strings.EqualFold(s, d.String()[:3])) {
			return d, true
		}
	}
	return 0, false
}

// hasDirective reports whether an expanded strptime format contains %<code>,
// skipping escaped %% literals.
func hasDirective(format string, code byte) bool {
	for i := 0; i < len(format); i++ {
		if format[i] != '%' {
			continue
		}
		i++
		if i == len(format) {
			return false
		}
		if format[i] == '%' {
			continue
		}
		if format[i] == code {
			return true
		}
	}
	return false
}

// centuryLen returns the width (1 or 2) of a century field [00, 99] at the start
// of s whose following text begins with literal, or -1 if no valid century matches.
func centuryLen(s, literal string) int {
	isDigit := func(b byte) bool { return b >= '0' && b <= '9' }
	for _, n := range []int{2, 1} {
		if len(s) < n {
			continue
		}
		allDigits := true
		for i := 0; i < n; i++ {
			if !isDigit(s[i]) {
				allDigits = false
				break
			}
		}
		if allDigits && strings.HasPrefix(s[n:], literal) {
			return n
		}
	}
	return -1
}

// parseTwoDigitInt parses a 1- or 2-digit non-negative ASCII decimal integer [0, 99].
func parseTwoDigitInt(s string) (int, bool) {
	if len(s) == 0 || len(s) > 2 {
		return 0, false
	}
	val := 0
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, false
		}
		val = val*10 + int(s[i]-'0')
	}
	return val, true
}

// Go's time layouts use zeros to require a fixed number of fractional digits.
func fixedSecondsLayout(part string) string {
	if len(part) < 2 || part[0] < '1' || part[0] > '9' || part[1] != 'S' {
		return ""
	}
	return "05.000000000"[:3+int(part[0]-'0')]
}

// fullNameLen returns the length of the matching English weekday or month name, or -1.
func fullNameLen[T interface {
	time.Month | time.Weekday
	String() string
}](s string, first, last T) int {
	for value := first; value <= last; value++ {
		name := value.String()
		if len(s) >= len(name) && strings.EqualFold(s[:len(name)], name) {
			return len(name)
		}
	}
	return -1
}

// epochSecondsLen returns the length of the optionally negative decimal integer at the
// start of s, or -1 if there is none.
func epochSecondsLen(s string) int {
	digits := strings.TrimPrefix(s, "-")
	n := len(digits) - len(strings.TrimLeft(digits, "0123456789"))
	if n == 0 {
		return -1
	}
	return len(s) - len(digits) + n
}

// zeroPadLeft pads s with leading zeros to length n. If s is already >= n chars or
// contains non-digits, s is returned unchanged. Used so %d/%m etc. accept both
// "1" and "01" (Go's time.Parse with "02"/"01" requires zero-padded).
func zeroPadLeft(s string, n int) string {
	if n <= 0 || len(s) >= n {
		return s
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return s
		}
	}
	return strings.Repeat("0", n-len(s)) + s
}

// parseFracLen returns the byte length of a strptime %f field in s: optional '.'
// followed by 0-6 digit runes (microseconds). For mixed modes: no fraction (""),
// dot only ("."), or digits (".1", ".123", etc.) are all valid.
// Returns (length, hasDigits). When hasDigits is false, treat as zero fractional seconds.
func parseFracLen(s string) (length int, hasDigits bool) {
	if s == "" {
		return 0, false
	}
	n := 0
	if s[0] == '.' {
		n = 1
	}
	digits := 0
	for n < len(s) && digits < 6 && s[n] >= '0' && s[n] <= '9' {
		n++
		digits++
	}
	return n, digits > 0
}

// fracSecondsLen returns the byte length of a '.' followed by one or more digits at
// the start of s, or 0 if s does not start with one.
func fracSecondsLen(s string) int {
	n := 1
	for n < len(s) && s[n] >= '0' && s[n] <= '9' {
		n++
	}
	if n == 1 || s[0] != '.' {
		return 0
	}
	return n
}

// spacePaddedNumberLen returns the width of one or two digits with optional space
// padding ("4", " 4", or "14"), or -1 if s does not start with such a field.
func spacePaddedNumberLen(s string) int {
	isDigit := func(b byte) bool { return b >= '0' && b <= '9' }
	if s == "" {
		return -1
	}
	if s[0] == ' ' {
		if len(s) > 1 && isDigit(s[1]) {
			return 2
		}
		return -1
	}
	if !isDigit(s[0]) {
		return -1
	}
	if len(s) > 1 && isDigit(s[1]) {
		return 2
	}
	return 1
}

var shorthandReplacer = strings.NewReplacer(
	"%%", "%%", // Keep escaped percent signs from starting shorthand expansions.
	"%c", "%a %b %e %H:%M:%S %Y",
	"%x", "%m/%d/%y",
	"%X", "%H:%M:%S",
	"%T", "%H:%M:%S",
	"%D", "%m/%d/%y",
	"%F", "%Y-%m-%d",
	"%R", "%H:%M",
	"%r", "%I:%M:%S %p",
	"%v", "%e-%b-%Y",
)

// expandShorthands handles C-library shorthands while preserving escaped percent signs.
func expandShorthands(format string) string {
	return shorthandReplacer.Replace(format)
}

var (
	// ErrFormatMismatch means that intervening text in the strptime format string did not
	// match within the parsed string.
	ErrFormatMismatch = errors.New("date format mismatch")
	// ErrFormatUnsupported means that the format string includes unsupported percent-escapes.
	ErrFormatUnsupported = errors.New("date format contains unsupported percent-encodings")

	formatMap = map[int]string{
		'a': "Mon",
		'A': "Monday",
		'b': "Jan",
		'B': "January",
		'C': "2006",
		'h': "Jan",
		'd': "02",
		'e': "_2",
		'f': "999999",
		'g': "",
		'G': "",
		'H': "15",
		'I': "03",
		'k': "15",
		'l': "03",
		'j': "__2",
		'm': "01",
		'M': "04",
		'N': "000000000",
		'p': "PM",
		's': "", // handled separately: Go has no template for this
		'S': "05",
		'U': "",
		'u': "Mon",
		'V': "",
		'W': "",
		'w': "Mon",
		'y': "06",
		'Y': "2006",
		'z': "-0700",
		'Z': "MST",
	}
)
