package lib

import (
	"bytes"
	"strings"
)

// * https://en.wikipedia.org/wiki/Tab-separated_values
// * https://www.iana.org/assignments/media-types/text/tab-separated-values
//   \n for newline,
//   \r for carriage return,
//   \t for tab,
//   \\ for backslash.

// TSVDecodeField is for the TSV record-reader.
func TSVDecodeField(input string) string {
	// Most fields have no escapes; return them without a copy.
	if strings.IndexByte(input, '\\') < 0 {
		return input
	}
	var buffer bytes.Buffer
	n := len(input)
	for i := 0; i < n; /* increment in loop */ {
		c := input[i]
		if c == '\\' && i < n-1 {
			d := input[i+1]
			switch d {
			case '\\':
				buffer.WriteByte('\\')
				i += 2
			case 'n':
				buffer.WriteByte('\n')
				i += 2
			case 'r':
				buffer.WriteByte('\r')
				i += 2
			case 't':
				buffer.WriteByte('\t')
				i += 2
			default:
				buffer.WriteByte(c)
				i++
			}
		} else {
			buffer.WriteByte(c)
			i++
		}
	}
	return buffer.String()
}

// TSVEncodeField is for the TSV record-writer.
func TSVEncodeField(input string) string {
	// Most fields have nothing to escape; return them without a copy.
	if strings.IndexAny(input, "\\\n\r\t") < 0 {
		return input
	}
	var buffer bytes.Buffer
	// Iterate over bytes, not runes: ranging over a string would turn each byte
	// which is not valid UTF-8 into U+FFFD. All the bytes we escape are ASCII.
	for i := 0; i < len(input); i++ {
		c := input[i]
		switch c {
		case '\\':
			buffer.WriteByte('\\')
			buffer.WriteByte('\\')
		case '\n':
			buffer.WriteByte('\\')
			buffer.WriteByte('n')
		case '\r':
			buffer.WriteByte('\\')
			buffer.WriteByte('r')
		case '\t':
			buffer.WriteByte('\\')
			buffer.WriteByte('t')
		default:
			buffer.WriteByte(c)
		}
	}
	return buffer.String()
}
