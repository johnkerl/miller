// Mlrval implements the Unmarshaler and Marshaler interfaces needed for
// marshaling/unmarshaling to/from JSON, via the UnmarshalJSON and FormatAsJSON
// methods.
//
// Please see also https://golang.org/pkg/encoding/json/

package mlrval

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"

	"github.com/johnkerl/miller/v6/pkg/colorizer"
	"github.com/johnkerl/miller/v6/pkg/lib"
)

const JSON_INDENT_STRING string = "  "

type TJSONFormatting int

const (
	JSON_SINGLE_LINE = 1
	JSON_MULTILINE   = 2
)

var errPrematureEOF = errors.New("JSON parser: unexpected premature EOF")

// The JSON decoder (https://golang.org/pkg/encoding/json/#Decoder) is quite
// nice. What we can have is:
//
// * Values: string, number, true, false, null
// * Arrays: '[' ... ']'
// * Objects: '{' ... '}'
//
// When we get the start token (if any): if it's a value that's it.
//
// Otherwise we got either array-start or object start.
//
// In the array case the decoder will deal with whitespace, commas, etc and
// return the array-values tokens while decoder.More(). Then we need to get the
// next token and verify it's close-bracket.
//
// For example on input '[1,2,3]', the start token is '['. While decoder.More()
// we get the 1,2,3. Then we read the next token and make sure it's ']'.
//
// In the object case the decoder will deal with whitespace, commas, etc and
// return the element tokens alternating key, value, key, value, while
// decoder.More(). Then we need to get the next token and verify it's
// close-bracket.
//
// For example on input '{"a":1,"b":2,"c"3]', the start token is '{'. While
// decoder.More() we get the "a",1,"b",2,"c",3. Then we read the next token and
// make sure it's '}'.
//
// In the case the input is of the form '[1,2,3][4,5,6]' -- i.e. a stream of
// valid JSON items -- we can use decoder.Buffered() to continue stream
// processing.
//
// json.Token holds one of the following types:
//
// * Delim, for the four JSON delimiters [ ] { }
// * bool, for JSON booleans
// * float64, for JSON numbers
// * Number, for JSON numbers
// * string, for JSON string literals
// * nil, for JSON null
//
// Note: we accept a sequence of valid JSON items, not just a JSON item.
// E.g. either
//
//   {
//     "a": 1,
//     "b": 2
//   }
//   {
//     "a": 3,
//     "b": 4
//   }
//
// or
//
//   [
//     {
//       "a": 1,
//       "b": 2
//     },
//     {
//       "a": 3,
//       "b": 4
//     }
//   ]
//
// This is so the Miller JSON record-reader can be streaming, not needing to
// ingest all records at once, and operable within a tail -f context.

func (mv *Mlrval) UnmarshalJSON(inputBytes []byte) error {
	*mv = *FromPending()
	pmv, err := TryUnmarshalJSON(inputBytes)
	if err != nil {
		return err
	}
	*mv = *pmv
	return nil
}

func TryUnmarshalJSON(inputBytes []byte) (pmv *Mlrval, err error) {
	decoder := json.NewDecoder(bytes.NewReader(inputBytes))
	pmv, eof, err := MlrvalDecodeFromJSON(decoder)
	if eof {
		return nil, errPrematureEOF
	}
	if err != nil {
		return nil, err
	}
	// The decoder stops after one value, e.g. after the 2023 in 2023-01-05.
	if _, err := decoder.Token(); err != io.EOF {
		return nil, errors.New("JSON parser: unexpected text after JSON value")
	}
	return pmv, nil
}

func MlrvalDecodeFromJSON(decoder *json.Decoder) (
	mlrval *Mlrval,
	eof bool,
	err error,
) {
	// Causes the decoder to unmarshal a number into an interface{} as a Number
	// instead of as a float64.
	decoder.UseNumber()

	startToken, err := decoder.Token()
	if err == io.EOF {
		return nil, true, nil
	}
	if err != nil {
		return nil, false, err
	}
	return MlrvalDecodeFromJSONToken(decoder, startToken)
}

// MlrvalDecodeFromJSONToken is like MlrvalDecodeFromJSON, but the caller has
// already read the first token of the value from the decoder.
func MlrvalDecodeFromJSONToken(decoder *json.Decoder, startToken json.Token) (
	mlrval *Mlrval,
	eof bool,
	err error,
) {
	delimiter, isDelim := startToken.(json.Delim)
	if !isDelim {
		if startToken == nil {
			return NULL, false, nil
		}

		sval, ok := startToken.(string)
		if ok {
			mlrval := FromString(sval)
			return mlrval, false, nil
		}

		bval, ok := startToken.(bool)
		if ok {
			return FromBool(bval), false, nil
		}

		nval, ok := startToken.(json.Number)
		if ok {
			mlrval := FromInferredType(nval.String())
			return mlrval, false, nil
		}

		return nil, false, fmt.Errorf(
			"JSON reader internal coding error: non-delimiter token unhandled",
		)

	} else {
		isArray := false
		var expectedClosingDelimiter rune
		var collectionType string

		switch delimiter {
		case '[':
			isArray = true
			expectedClosingDelimiter = ']'
			collectionType = "JSON array"
		case '{':
			isArray = false
			expectedClosingDelimiter = '}'
			collectionType = "JSON object`"
		default:
			return nil, false, fmt.Errorf(
				"JSON reader: Unhandled opening delimiter \"%s\"", string(delimiter),
			)
		}

		// Will be assigned as an array or a map
		var mv *Mlrval

		if isArray {
			mv = FromEmptyArray()

			for decoder.More() {
				element, eof, err := MlrvalDecodeFromJSON(decoder)
				if eof {
					return nil, false, errPrematureEOF
				}
				if err != nil {
					return nil, false, err
				}
				mv.ArrayAppend(element)
			}
		} else {
			mv = FromEmptyMap()

			for decoder.More() {
				key, eof, err := MlrvalDecodeFromJSON(decoder)
				if eof {
					return nil, false, errPrematureEOF
				}
				if err != nil {
					return nil, false, err
				}
				if !key.IsStringOrVoid() {
					return nil, false, fmt.Errorf(
						// TODO: print out what was gotten
						"mlr JSON reader: object keys must be string-valued",
					)
				}

				value, eof, err := MlrvalDecodeFromJSON(decoder)
				if eof {
					return nil, false, errPrematureEOF
				}
				if err != nil {
					return nil, false, err
				}

				// xxx check here string-valued key
				mv.MapPut(key, value)
			}
		}

		imbalanceError := fmt.Errorf(
			"JSON reader: did not find closing token \"%s\" for %s",
			string(expectedClosingDelimiter),
			collectionType,
		)

		endToken, err := decoder.Token()
		if err == io.EOF {
			return nil, false, fmt.Errorf("JSON parser: unexpected premature EOF")
		}
		if err != nil {
			return nil, false, err
		}
		if endToken == nil {
			return nil, false, imbalanceError
		}
		dval, ok := endToken.(json.Delim)
		if !ok {
			return nil, false, imbalanceError
		}
		if rune(dval) != expectedClosingDelimiter {
			return nil, false, imbalanceError
		}

		return mv, false, nil
	}
}

func (mv *Mlrval) FormatAsJSON(
	jsonFormatting TJSONFormatting,
	outputIsStdout bool,
) (string, error) {
	return mv.marshalJSONAux(jsonFormatting, 1, outputIsStdout)
}

func (mv *Mlrval) marshalJSONAux(
	jsonFormatting TJSONFormatting,
	elementNestingDepth int,
	outputIsStdout bool,
) (string, error) {
	switch mv.Type() {
	case MT_PENDING:
		return mv.marshalJSONPending(outputIsStdout)
	case MT_ERROR:
		return mv.marshalJSONError(outputIsStdout)
	case MT_ABSENT:
		return mv.marshalJSONAbsent(outputIsStdout)
	case MT_NULL:
		return mv.marshalJSONNull(outputIsStdout)
	case MT_VOID:
		return mv.marshalJSONVoid(outputIsStdout)
	case MT_STRING:
		return mv.marshalJSONString(outputIsStdout)
	case MT_BYTES:
		return mv.marshalJSONBytes(outputIsStdout)
	case MT_INT:
		return mv.marshalJSONInt(outputIsStdout)
	case MT_FLOAT:
		return mv.marshalJSONFloat(outputIsStdout)
	case MT_BOOL:
		return mv.marshalJSONBool(outputIsStdout)
	case MT_ARRAY:
		return mv.marshalJSONArray(jsonFormatting, elementNestingDepth, outputIsStdout)
	case MT_MAP:
		return mv.marshalJSONMap(jsonFormatting, elementNestingDepth, outputIsStdout)
	case MT_FUNC:
		return mv.marshalJSONFunc(outputIsStdout)
	case MT_DIM: // MT_DIM is one past the last valid type
		return "", fmt.Errorf("internal coding error detected")
	}
	return "", fmt.Errorf("internal coding error detected")
}

// TYPE-SPECIFIC MARSHALERS

func (mv *Mlrval) marshalJSONPending(outputIsStdout bool) (string, error) {
	lib.InternalCodingErrorIf(mv.mvtype != MT_PENDING)
	return "", fmt.Errorf(
		"internal coding error: pending-values should not have been produced",
	)
}

func (mv *Mlrval) marshalJSONError(outputIsStdout bool) (string, error) {
	lib.InternalCodingErrorIf(mv.mvtype != MT_ERROR)
	return colorizer.MaybeColorizeValue(mv.printrep, outputIsStdout), nil
}

// Arrays can have absent elements, e.g. [$x, $y] when there is no field y. Write them as null, like null-gaps.
func (mv *Mlrval) marshalJSONAbsent(outputIsStdout bool) (string, error) {
	lib.InternalCodingErrorIf(mv.mvtype != MT_ABSENT)
	return colorizer.MaybeColorizeValue("null", outputIsStdout), nil
}

func (mv *Mlrval) marshalJSONNull(outputIsStdout bool) (string, error) {
	lib.InternalCodingErrorIf(mv.mvtype != MT_NULL)
	return colorizer.MaybeColorizeValue("null", outputIsStdout), nil
}

func (mv *Mlrval) marshalJSONVoid(outputIsStdout bool) (string, error) {
	lib.InternalCodingErrorIf(mv.mvtype != MT_VOID)
	return colorizer.MaybeColorizeValue("\"\"", outputIsStdout), nil
}

func (mv *Mlrval) marshalJSONString(outputIsStdout bool) (string, error) {
	lib.InternalCodingErrorIf(mv.mvtype != MT_STRING)

	return colorizer.MaybeColorizeValue(millerJSONEncodeString(mv.printrep), outputIsStdout), nil
}

// Function literals can be held in arrays and maps. Write them as their names,
// which is what printing one on its own does.
func (mv *Mlrval) marshalJSONFunc(outputIsStdout bool) (string, error) {
	lib.InternalCodingErrorIf(mv.mvtype != MT_FUNC)
	return colorizer.MaybeColorizeValue(millerJSONEncodeString(mv.printrep), outputIsStdout), nil
}

// Bytes are JSON-encoded as their hex representation, quoted as a JSON
// string. Hex is quote-safe ASCII so no further escaping is needed.
func (mv *Mlrval) marshalJSONBytes(outputIsStdout bool) (string, error) {
	lib.InternalCodingErrorIf(mv.mvtype != MT_BYTES)
	return colorizer.MaybeColorizeValue(`"`+mv.String()+`"`, outputIsStdout), nil
}

// Wraps with double-quotes and escape-encoded JSON-special characters.
//
// Per https://www.json.org/json-en.html:
//
// * Escapes: \b \f \n \r \t \u
// * Acceptable ranges: 0x20..0x10FFFF
//
// Since these are bytes here, we only need to check < 0x20, and special-case the five valid
// escapes, and then \u the rest.

func millerJSONEncodeString(input string) string {
	if !jsonStringNeedsEscape(input) {
		return "\"" + input + "\""
	}

	var buffer bytes.Buffer
	buffer.WriteByte('"')

	for _, b := range []byte(input) {
		switch b {
		case '\\':
			buffer.WriteByte('\\')
			buffer.WriteByte('\\')
		case '\b':
			buffer.WriteByte('\\')
			buffer.WriteByte('b')
		case '\f':
			buffer.WriteByte('\\')
			buffer.WriteByte('f')
		case '\n':
			buffer.WriteByte('\\')
			buffer.WriteByte('n')
		case '\r':
			buffer.WriteByte('\\')
			buffer.WriteByte('r')
		case '\t':
			buffer.WriteByte('\\')
			buffer.WriteByte('t')
		case '"':
			buffer.WriteByte('\\')
			buffer.WriteByte('"')
		default:
			if b < 0x20 {
				s := fmt.Sprintf("\\u%04x", b)
				buffer.WriteString(s)
			} else {
				buffer.WriteByte(b)
			}
		}
	}

	buffer.WriteByte('"')
	return buffer.String()
}

// jsonStringNeedsEscape reports whether millerJSONEncodeString must escape a byte of input.
func jsonStringNeedsEscape(input string) bool {
	for i := 0; i < len(input); i++ {
		if b := input[i]; b < 0x20 || b == '"' || b == '\\' {
			return true
		}
	}
	return false
}

func (mv *Mlrval) marshalJSONInt(outputIsStdout bool) (string, error) {
	lib.InternalCodingErrorIf(mv.mvtype != MT_INT)
	// Other formats would use mv.String(): for example, if the user used hex
	// format, we would emit whatever they set. However, for JSON, we are
	// required to disrespect the user's formatting, and only emit decimal.
	// See also https://github.com/johnkerl/miller/issues/1761.
	ival, ok := mv.GetIntValue()
	if !ok {
		panic("Internal coding error: int-typed mlrval denied int access")
	}
	s := strconv.FormatInt(ival, 10)
	return colorizer.MaybeColorizeValue(s, outputIsStdout), nil
}

func (mv *Mlrval) marshalJSONFloat(outputIsStdout bool) (string, error) {
	lib.InternalCodingErrorIf(mv.mvtype != MT_FLOAT)
	s := mv.String()
	// Miller type-inference accepts various number formats which the JSON
	// grammar disallows: leading zeros like 004.56, leading '+', bare leading
	// or trailing decimal points like .56 or 4., etc. Normally we preserve the
	// user's original formatting on output; however, for JSON, we are required
	// to disrespect the user's formatting whenever it would produce invalid
	// JSON, and re-render the number. This parallels marshalJSONInt.
	// See also https://github.com/johnkerl/miller/issues/1114
	// and https://github.com/johnkerl/miller/issues/1293.
	if !isValidJSONNumber(s) {
		fval, ok := mv.GetFloatValue()
		if !ok {
			panic("Internal coding error: float-typed mlrval denied float access")
		}
		// JSON has no infinity and no NaN. strconv.FormatFloat renders them as
		// "+Inf", "-Inf" and "NaN", which is the same text this check exists to
		// reject, so re-rendering would emit an invalid JSON number. Write the
		// text as a JSON string instead: it is the value the other output
		// formats print, and it keeps the output valid JSON.
		switch {
		case math.IsNaN(fval):
			s = `"NaN"`
		case math.IsInf(fval, 1):
			s = `"+Inf"`
		case math.IsInf(fval, -1):
			s = `"-Inf"`
		default:
			s = strconv.FormatFloat(fval, 'f', -1, 64)
		}
	}
	return colorizer.MaybeColorizeValue(s, outputIsStdout), nil
}

// isValidJSONNumber determines whether a string lies within the JSON grammar
// for numbers, namely, -?(0|[1-9][0-9]*)(\.[0-9]+)?([eE][+-]?[0-9]+)?.
func isValidJSONNumber(s string) bool {
	n := len(s)
	i := 0

	if i >= n {
		return false
	}
	if s[i] == '-' {
		i++
	}

	// Integer part: '0' alone, or a nonzero digit followed by any digits.
	if i >= n {
		return false
	}
	if s[i] == '0' {
		i++
	} else if '1' <= s[i] && s[i] <= '9' {
		i++
		for i < n && '0' <= s[i] && s[i] <= '9' {
			i++
		}
	} else {
		return false
	}

	// Optional fractional part: '.' followed by one or more digits.
	if i < n && s[i] == '.' {
		i++
		if i >= n || s[i] < '0' || s[i] > '9' {
			return false
		}
		for i < n && '0' <= s[i] && s[i] <= '9' {
			i++
		}
	}

	// Optional exponent part: 'e'/'E', optional sign, one or more digits.
	if i < n && (s[i] == 'e' || s[i] == 'E') {
		i++
		if i < n && (s[i] == '+' || s[i] == '-') {
			i++
		}
		if i >= n || s[i] < '0' || s[i] > '9' {
			return false
		}
		for i < n && '0' <= s[i] && s[i] <= '9' {
			i++
		}
	}

	return i == n
}

func (mv *Mlrval) marshalJSONBool(outputIsStdout bool) (string, error) {
	lib.InternalCodingErrorIf(mv.mvtype != MT_BOOL)
	return colorizer.MaybeColorizeValue(mv.String(), outputIsStdout), nil
}

func (mv *Mlrval) marshalJSONArray(
	jsonFormatting TJSONFormatting,
	elementNestingDepth int,
	outputIsStdout bool,
) (string, error) {
	lib.InternalCodingErrorIf(mv.mvtype != MT_ARRAY)
	lib.InternalCodingErrorIf(jsonFormatting != JSON_SINGLE_LINE && jsonFormatting != JSON_MULTILINE)

	// Put an array of all-terminal nodes all on one line, like '[1,2,3,4,5].

	// TODO: libify
	allTerminal := true
	for _, element := range mv.intf.([]*Mlrval) {
		if element.IsArrayOrMap() {
			allTerminal = false
			break
		}
	}

	if allTerminal || (jsonFormatting == JSON_SINGLE_LINE) {
		return mv.marshalJSONArraySingleLine(elementNestingDepth, outputIsStdout)
	}
	return mv.marshalJSONArrayMultipleLines(jsonFormatting, elementNestingDepth, outputIsStdout)
}

func (mv *Mlrval) marshalJSONArraySingleLine(
	elementNestingDepth int,
	outputIsStdout bool,
) (string, error) {
	n := len(mv.intf.([]*Mlrval))
	var buffer bytes.Buffer
	buffer.WriteByte('[')

	for i, element := range mv.intf.([]*Mlrval) {
		elementString, err := element.marshalJSONAux(JSON_SINGLE_LINE, elementNestingDepth+1, outputIsStdout)
		if err != nil {
			return "", err
		}
		buffer.WriteString(elementString)
		if i < n-1 {
			buffer.WriteString(", ")
		}
	}
	buffer.WriteByte(']')
	return buffer.String(), nil
}

// The element nesting depth is how deeply our element should be indented. Our
// closing bracket is indented one less than that. For example, a
// record '{"a":1,"b":[3,[4,5],6]"c":7}' should be formatted as
//
// {
//   "a": 1,
//   "b": [    <-- root-level map element nesting depth is 1
//     3,      <-- this array's element nesting depth is 2
//     [4, 5],
//     6
//   ],        <-- this array's closing-bracket is 1, one less than its element nesting detph
//   "c": 7
// }

func (mv *Mlrval) marshalJSONArrayMultipleLines(
	jsonFormatting TJSONFormatting,
	elementNestingDepth int,
	outputIsStdout bool,
) (string, error) {
	n := len(mv.intf.([]*Mlrval))
	var buffer bytes.Buffer

	// Write empty array as '[]'
	buffer.WriteByte('[')
	if n > 0 {
		buffer.WriteByte('\n')
	}

	for i, element := range mv.intf.([]*Mlrval) {
		elementString, err := element.marshalJSONAux(jsonFormatting, elementNestingDepth+1, outputIsStdout)
		if err != nil {
			return "", err
		}
		for range elementNestingDepth {
			buffer.WriteString(JSON_INDENT_STRING)
		}
		buffer.WriteString(elementString)
		if i < n-1 {
			buffer.WriteString(",")
		}
		buffer.WriteString("\n")
	}

	// Write empty array as '[]'
	if n > 0 {
		for i := 0; i < elementNestingDepth-1; i++ {
			buffer.WriteString(JSON_INDENT_STRING)
		}
	}

	buffer.WriteByte(']')
	return buffer.String(), nil
}

func (mv *Mlrval) marshalJSONMap(
	jsonFormatting TJSONFormatting,
	elementNestingDepth int,
	outputIsStdout bool,
) (string, error) {
	lib.InternalCodingErrorIf(mv.mvtype != MT_MAP)
	s, err := mv.intf.(*Mlrmap).marshalJSONAux(jsonFormatting, elementNestingDepth, outputIsStdout)
	if err != nil {
		return "", err
	}
	return s, nil
}
