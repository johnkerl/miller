package mlrval

import (
	"strconv"

	"github.com/johnkerl/miller/v6/pkg/scan"
)

// Note: we do not infer bools from data files by default. Users can opt in to
// having specific strings of their choice (e.g. "True"/"False", "yes"/"no")
// inferred as booleans using the --infer-true and --infer-false flags. See
// https://github.com/johnkerl/miller/issues/1651.

// It's essential that we use mv.Type() not mv.mvtype since types are
// JIT-computed on first access for most data-file values. See type.go for more
// information.

func (mv *Mlrval) Type() MVType {
	if mv.mvtype == MT_PENDING {
		packageLevelInferrer(mv)
	}
	return mv.mvtype
}

// Support for mlr -S, mlr -A, mlr -O.
type tInferrer func(mv *Mlrval) *Mlrval

var packageLevelInferrer tInferrer = inferNormally

// SetInferrerOctalAsInt is for mlr -O.
func SetInferrerOctalAsInt() {
	packageLevelInferrer = inferWithOctalAsInt
}

// SetInferrerIntAsFloat is for mlr -F.
func SetInferrerIntAsFloat() {
	packageLevelInferrer = inferWithIntAsFloat
}

// SetInferrerStringOnly is for mlr -S.
func SetInferrerStringOnly() {
	packageLevelInferrer = inferString
}

// inferrerBooleanTable supports mlr --infer-true and --infer-false: it maps
// user-specified strings (e.g. "True", "yes", "off") to the boolean values
// they should be inferred as when read from data files. It is nil unless one
// of those flags was provided; the nil check keeps the default inference path
// cheap.
var inferrerBooleanTable map[string]bool = nil

// SetInferrerBooleanStrings is for mlr --infer-true and --infer-false: each of
// the given strings will be inferred, when read from data files, as a boolean
// with the given value. Note that this has no effect when -S is in effect,
// since -S bypasses all type inference.
func SetInferrerBooleanStrings(printreps []string, boolval bool) {
	if inferrerBooleanTable == nil {
		inferrerBooleanTable = make(map[string]bool)
	}
	for _, printrep := range printreps {
		if printrep != "" {
			inferrerBooleanTable[printrep] = boolval
		}
	}
}

// tryInferBoolean checks the user-specified boolean-strings table (mlr
// --infer-true / --infer-false), returning nil if the table is unset or the
// value isn't in it.
func tryInferBoolean(mv *Mlrval) *Mlrval {
	if inferrerBooleanTable != nil {
		if boolval, ok := inferrerBooleanTable[mv.printrep]; ok {
			return mv.SetFromPrevalidatedBooleanString(mv.printrep, boolval)
		}
	}
	return nil
}

func inferNormally(mv *Mlrval) *Mlrval {
	if bv := tryInferBoolean(mv); bv != nil {
		return bv
	}
	scanType := scan.FindScanType(mv.printrep)
	return normalInferrerTable[scanType](mv)
}

// inferWithOctalAsInt uses the leading-zero-as-int inferrer table (mlr -O).
func inferWithOctalAsInt(mv *Mlrval) *Mlrval {
	if bv := tryInferBoolean(mv); bv != nil {
		return bv
	}
	scanType := scan.FindScanType(mv.printrep)
	return leadingZeroAsIntInferrerTable[scanType](mv)
}

// inferWithIntAsFloat is for mlr -A.
func inferWithIntAsFloat(mv *Mlrval) *Mlrval {
	inferNormally(mv)
	if mv.Type() == MT_INT {
		mv.intf = float64(mv.intf.(int64))
		mv.mvtype = MT_FLOAT
	}
	return mv
}

// inferString is for mlr -S.
func inferString(mv *Mlrval) *Mlrval {
	return mv.SetFromString(mv.printrep)
}

// Important: synchronize this with the type-ordering in the scan package.
var normalInferrerTable []tInferrer = []tInferrer{
	inferString,
	inferDecimalInt,
	inferString, // inferLeadingZeroDecimalIntAsInt,
	inferOctalInt,
	inferString, // inferFromLeadingZeroOctalIntAsInt,
	inferHexInt,
	inferBinaryInt,
	inferMaybeFloat,
}

// Important: synchronize this with the type-ordering in the scan package.
var leadingZeroAsIntInferrerTable []tInferrer = []tInferrer{
	inferString,
	inferDecimalInt,
	inferLeadingZeroDecimalIntAsInt,
	inferOctalInt,
	inferFromLeadingZeroOctalIntAsInt,
	inferHexInt,
	inferBinaryInt,
	inferMaybeFloat,
}

// inferDecimalInt parses a base-10 integer. Digit strings which are too large
// for 64 bits are scanned as float, as for other numbers which are not
// scannable as int.
func inferDecimalInt(mv *Mlrval) *Mlrval {
	intval, err := strconv.ParseInt(mv.printrep, 10, 64)
	if err == nil {
		return mv.SetFromPrevalidatedIntString(mv.printrep, intval)
	}
	return inferMaybeFloat(mv)
}

// inferLeadingZeroDecimalIntAsInt parses base-10 integers when leading zeros are allowed.
func inferLeadingZeroDecimalIntAsInt(mv *Mlrval) *Mlrval {
	intval, err := strconv.ParseInt(mv.printrep, 10, 64)
	if err == nil {
		return mv.SetFromPrevalidatedIntString(mv.printrep, intval)
	}
	return inferMaybeFloat(mv)
}

// inferOctalInt parses explicit 0o-prefixed octal integers.
// E.g. explicit 0o377, not 0377
func inferOctalInt(mv *Mlrval) *Mlrval {
	return inferBaseInt(mv, 8)
}

// inferFromLeadingZeroOctalIntAsInt parses 0-prefixed octal integers.
func inferFromLeadingZeroOctalIntAsInt(mv *Mlrval) *Mlrval {
	intval, err := strconv.ParseInt(mv.printrep, 8, 64)
	if err == nil {
		return mv.SetFromPrevalidatedIntString(mv.printrep, intval)
	}
	return mv.SetFromString(mv.printrep)
}

// inferHexInt parses 0x-prefixed hex integers with two's-complement handling.
func inferHexInt(mv *Mlrval) *Mlrval {
	var input string
	var negate bool
	// Skip known leading 0x or -0x prefix
	switch mv.printrep[0] {
	case '-':
		input = mv.printrep[3:]
		negate = true
	case '+':
		input = mv.printrep[3:]
		negate = false
	default:
		input = mv.printrep[2:]
		negate = false
	}

	// Following twos-complement formatting familiar from all manner of
	// languages, including C which was Miller's original implementation
	// language, we want to allow 0x00....00 through 0x7f....ff as positive
	// 64-bit integers and 0x80....00 through 0xff....ff as negative ones. Go's
	// signed-int parsing explicitly doesn't allow that, but we don't want Go
	// semantics to dictate Miller semantics.  So, we try signed-int parsing
	// for 0x00....00 through 0x7f....ff, as well as positive or negative
	// decimal. Failing that, we try unsigned-int parsing for 0x80....00
	// through 0xff....ff.

	i0 := input[0]
	if len(input) == 16 && ('8' <= i0 && i0 <= 'f') {
		uintval, err := strconv.ParseUint(input, 16, 64)
		intval := int64(uintval)
		if negate {
			intval = -intval
		}
		if err == nil {
			return mv.SetFromPrevalidatedIntString(mv.printrep, intval)
		}
		return mv.SetFromString(mv.printrep)
	}
	intval, err := strconv.ParseInt(input, 16, 64)
	if negate {
		intval = -intval
	}
	if err == nil {
		return mv.SetFromPrevalidatedIntString(mv.printrep, intval)
	} else {
		return mv.SetFromString(mv.printrep)
	}

}

// inferBinaryInt parses 0b-prefixed binary integers.
func inferBinaryInt(mv *Mlrval) *Mlrval {
	return inferBaseInt(mv, 2)
}

// inferMaybeFloat parses floating-point values or keeps the value as a string.
func inferMaybeFloat(mv *Mlrval) *Mlrval {
	floatval, err := strconv.ParseFloat(mv.printrep, 64)
	if err == nil {
		return mv.SetFromPrevalidatedFloatString(mv.printrep, floatval)
	}
	return mv.SetFromString(mv.printrep)
}

// inferBaseInt is shared code for parsing 0o/0b integers.
func inferBaseInt(mv *Mlrval, base int) *Mlrval {
	var input string
	var negate bool
	// Skip known leading 0x or -0x prefix
	switch mv.printrep[0] {
	case '-':
		input = mv.printrep[3:]
		negate = true
	case '+':
		input = mv.printrep[3:]
		negate = false
	default:
		input = mv.printrep[2:]
		negate = false
	}
	intval, err := strconv.ParseInt(input, base, 64)
	if err == nil {
		if negate {
			intval = -intval
		}
		return mv.SetFromPrevalidatedIntString(mv.printrep, intval)
	}
	return mv.SetFromString(mv.printrep)
}
