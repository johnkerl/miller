package mlrval

import (
	"encoding/binary"
	"math"
	"strings"
	"unsafe"
)

// RecordPacker converts records to and from a compact byte encoding, for verbs
// such as sort and tac which hold many records until end of stream. An Mlrmap
// costs about 100 bytes per field on top of the field's text and, since fields
// are drawn from batch-sized slabs, keeping one field of a record keeps the
// whole batch. The encoding costs a byte or two per field on top of the text.
type RecordPacker struct {
	schemas     [][]string     // distinct lists of field names
	schemaIndex map[string]int // from encoded field names to index in schemas
	lastSchema  int            // for the most recently packed record
	boxed       []*Mlrval      // values of the types which aren't encoded as bytes
	longTexts   []string       // texts which aren't encoded as bytes
	recentTexts []recentText   // for each field position, the most recent long text
	keyBuffer   []byte
}

// Texts at least this long are kept as strings of their own, so that records
// which share a text (e.g. after nest) can keep on sharing it.
const packedLongTextLength = 128

type recentText struct {
	original string
	index    int // of the copy, in RecordPacker.longTexts
}

func NewRecordPacker() *RecordPacker {
	return &RecordPacker{schemaIndex: make(map[string]int)}
}

// Each encoded value starts with a varint: 16 times the length of its text, plus one
// of these.
const (
	packedPending     = iota + 1 // from-data value whose type hasn't been inferred yet
	packedString                 // includes empty
	packedInt                    // computed int, without text
	packedIntText                // int, with original formatting
	packedFloat                  // computed float, without text
	packedFloatText              // float, with original formatting
	packedPendingLong            // like packedPending, but with index into RecordPacker.longTexts rather than length
	packedStringLong             // likewise for packedString
	packedBoxed                  // anything else, such as maps: index into RecordPacker.boxed
)

// Append appends the encoded record to the buffer. The packer may keep
// references to the record's map-valued and array-valued fields, so the caller
// gives up the record.
func (packer *RecordPacker) Append(buffer []byte, record *Mlrmap) []byte {
	buffer = binary.AppendUvarint(buffer, uint64(packer.findSchema(record)))
	position := -1
	for pe := record.Head; pe != nil; pe = pe.Next {
		position++
		value := pe.Value
		text := ""
		if value.printrepValid {
			text = value.printrep
		}
		textHeader := uint64(len(text)) << 4
		switch {
		case len(text) >= packedLongTextLength && (value.mvtype == MT_PENDING || value.mvtype == MT_STRING):
			kind := uint64(packedPendingLong)
			if value.mvtype == MT_STRING {
				kind = packedStringLong
			}
			buffer = binary.AppendUvarint(buffer, uint64(packer.addLongText(position, text))<<4|kind)
			text = ""
		case value.mvtype == MT_PENDING && value.printrepValid:
			buffer = binary.AppendUvarint(buffer, textHeader|packedPending)
		case value.mvtype == MT_STRING && value.printrepValid && text != "",
			value.mvtype == MT_VOID && value.printrepValid && text == "":
			buffer = binary.AppendUvarint(buffer, textHeader|packedString)
		case value.mvtype == MT_INT:
			kind := uint64(packedInt)
			if value.printrepValid {
				kind = packedIntText
			}
			buffer = binary.AppendUvarint(buffer, textHeader|kind)
			buffer = binary.AppendVarint(buffer, value.intf.(int64))
		case value.mvtype == MT_FLOAT:
			kind := uint64(packedFloat)
			if value.printrepValid {
				kind = packedFloatText
			}
			buffer = binary.AppendUvarint(buffer, textHeader|kind)
			buffer = binary.LittleEndian.AppendUint64(buffer, math.Float64bits(value.intf.(float64)))
		default:
			buffer = binary.AppendUvarint(buffer, uint64(len(packer.boxed))<<4|packedBoxed)
			packer.boxed = append(packer.boxed, value)
			text = ""
		}
		buffer = append(buffer, text...)
	}
	return buffer
}

// addLongText returns the index in packer.longTexts of a copy of the text. If the
// previous record with a long text at the same position has the very same string,
// not just an equal one, there is no new copy.
func (packer *RecordPacker) addLongText(position int, text string) int {
	for len(packer.recentTexts) <= position {
		packer.recentTexts = append(packer.recentTexts, recentText{})
	}
	recent := &packer.recentTexts[position]
	if len(recent.original) != len(text) || unsafe.StringData(recent.original) != unsafe.StringData(text) {
		*recent = recentText{original: text, index: len(packer.longTexts)}
		packer.longTexts = append(packer.longTexts, strings.Clone(text))
	}
	return recent.index
}

// findSchema returns the index in packer.schemas of the record's field names, adding them if new.
func (packer *RecordPacker) findSchema(record *Mlrmap) int {
	if len(packer.schemas) > 0 && hasFieldNames(record, packer.schemas[packer.lastSchema]) {
		return packer.lastSchema
	}

	buffer := packer.keyBuffer[:0]
	for pe := record.Head; pe != nil; pe = pe.Next {
		buffer = binary.AppendUvarint(buffer, uint64(len(pe.Key)))
		buffer = append(buffer, pe.Key...)
	}
	packer.keyBuffer = buffer

	index, found := packer.schemaIndex[string(buffer)]
	if !found {
		encoded := string(buffer)
		names := make([]string, record.FieldCount)
		rest := encoded
		for i := range names {
			var n uint64
			n, rest = cutUvarint(rest)
			names[i], rest = rest[:n], rest[n:]
		}
		index = len(packer.schemas)
		packer.schemas = append(packer.schemas, names)
		packer.schemaIndex[encoded] = index
	}
	packer.lastSchema = index
	return index
}

func hasFieldNames(record *Mlrmap, names []string) bool {
	if int64(len(names)) != record.FieldCount {
		return false
	}
	i := 0
	for pe := record.Head; pe != nil; pe = pe.Next {
		if pe.Key != names[i] {
			return false
		}
		i++
	}
	return true
}

// Unpack returns the record encoded by Append, drawing its fields from the arena.
func (packer *RecordPacker) Unpack(data string, arena *RecordArena) *Mlrmap {
	record := arena.NewRecord()
	schema, data := cutUvarint(data)
	for _, name := range packer.schemas[schema] {
		var header uint64
		header, data = cutUvarint(data)
		n, kind := header>>4, header&15

		entry := arena.newEntry(name, "")
		record.linkNewEntry(entry)
		if kind == packedBoxed {
			entry.Value = packer.boxed[n]
			continue
		}

		value := entry.Value
		switch kind {
		case packedPendingLong:
			value.printrep = packer.longTexts[n]
			continue
		case packedStringLong:
			value.mvtype = MT_STRING
			value.printrep = packer.longTexts[n]
			continue
		case packedString:
			value.mvtype = MT_STRING
			if n == 0 {
				value.mvtype = MT_VOID
			}
		case packedInt, packedIntText:
			var bits uint64
			bits, data = cutUvarint(data)
			value.mvtype = MT_INT
			value.intf = int64(bits>>1) ^ -int64(bits&1) // zigzag, as in binary.Varint
			value.printrepValid = kind == packedIntText
		case packedFloat, packedFloatText:
			value.mvtype = MT_FLOAT
			value.intf = math.Float64frombits(binary.LittleEndian.Uint64([]byte(data[:8])))
			value.printrepValid = kind == packedFloatText
			data = data[8:]
		}
		value.printrep, data = data[:n], data[n:]
	}
	return record
}

// CopyDetached is like Copy, but the copy doesn't keep the text of the rest of
// the value's record in memory.
func (mv *Mlrval) CopyDetached() *Mlrval {
	other := mv.Copy()
	other.printrep = strings.Clone(mv.printrep)
	return other
}

// cutUvarint is binary.Uvarint for strings. It returns the value and the rest of the string.
func cutUvarint(s string) (uint64, string) {
	var value uint64
	for i := 0; ; i++ {
		b := s[i]
		value |= uint64(b&0x7f) << (7 * i)
		if b < 0x80 {
			return value, s[i+1:]
		}
	}
}
