package types

import (
	"math"
	"strings"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/assert"

	"github.com/johnkerl/miller/v6/pkg/mlrval"
)

func recordForStoreTest(fields ...any) *mlrval.Mlrmap {
	record := mlrval.NewMlrmapAsRecord()
	for i := 0; i < len(fields); i += 2 {
		record.PutReference(fields[i].(string), fields[i+1].(*mlrval.Mlrval))
	}
	return record
}

func TestRecordStoreKeepsValuesAsTheyWere(t *testing.T) {
	inferredInt := mlrval.FromDeferredType("0xff")
	assert.Equal(t, mlrval.MT_INT, inferredInt.Type())
	inferredFloat := mlrval.FromDeferredType("1.500")
	assert.Equal(t, mlrval.MT_FLOAT, inferredFloat.Type())

	submap := mlrval.FromMap(recordForStoreTest("x", mlrval.FromInt(3)))
	values := []*mlrval.Mlrval{
		mlrval.FromDeferredType(""),
		mlrval.FromDeferredType("abc"),
		mlrval.FromDeferredType("0x10"),
		mlrval.FromDeferredType(strings.Repeat("long", 1000)),
		mlrval.FromString(strings.Repeat("long", 1000)),
		mlrval.FromString("123"), // stays a string
		mlrval.FromString("héllo\n\x00\xff"),
		mlrval.VOID,
		inferredInt,
		inferredFloat,
		mlrval.FromInt(0),
		mlrval.FromInt(-1),
		mlrval.FromInt(math.MaxInt64),
		mlrval.FromInt(math.MinInt64),
		mlrval.FromFloat(0.1),
		mlrval.FromFloat(math.Copysign(0, -1)),
		mlrval.FromFloat(math.Inf(-1)),
		mlrval.TRUE,
		mlrval.FALSE,
		mlrval.FromBytes([]byte{0, 1, 2}),
		submap,
		mlrval.FromArray([]*mlrval.Mlrval{mlrval.FromInt(1), mlrval.FromString("a")}),
		mlrval.FromAnonymousError(),
		mlrval.ABSENT,
	}

	record := mlrval.NewMlrmapAsRecord()
	for i, value := range values {
		record.PutReference("field"+string(rune('a'+i)), value)
	}
	expected := record.Copy()

	store := NewRecordStore()
	ref := store.Add(&RecordAndContext{Record: record})
	actual := store.Get(ref).Record

	assert.Equal(t, expected.FieldCount, actual.FieldCount)
	pa := actual.Head
	for pe := expected.Head; pe != nil; pe = pe.Next {
		assert.Equal(t, pe.Key, pa.Key)
		// Compares unexported parts too: type or lack of it, number, and original formatting.
		assert.Equal(t, pe.Value, pa.Value, pe.Key)
		pa = pa.Next
	}
	assert.Nil(t, pa)
}

func TestRecordStoreKeepsSharedTextShared(t *testing.T) {
	text := strings.Repeat("x", 100000)
	store := NewRecordStore()
	refs := make([]RecordRef, 1000)
	for i := range refs {
		record := recordForStoreTest("i", mlrval.FromInt(int64(i)), "text", mlrval.FromDeferredType(text))
		refs[i] = store.Add(&RecordAndContext{Record: record})
	}
	assert.Len(t, store.blocks, 1)
	first := store.Get(refs[0]).Record.Get("text").String()
	last := store.Get(refs[999]).Record.Get("text").String()
	assert.Equal(t, text, last)
	assert.Same(t, unsafe.StringData(first), unsafe.StringData(last))
}

func TestRecordStoreTellsContextsApart(t *testing.T) {
	contexts := []Context{
		{FILENAME: "a", FILENUM: 1},
		{FILENAME: "b", FILENUM: 1},
		{FILENAME: "b", FILENUM: 2},
		{FILENAME: "b", FILENUM: 2, JSONHadBrackets: true},
		{FILENAME: "b", FILENUM: 2, JSONHadBrackets: true, HeaderFieldNames: []string{"x"}},
		{FILENAME: "b", FILENUM: 2, JSONHadBrackets: true, HeaderFieldNames: []string{"y"}},
	}
	store := NewRecordStore()
	refs := make([]RecordRef, len(contexts))
	for i, context := range contexts {
		refs[i] = store.Add(&RecordAndContext{Record: recordForStoreTest(), Context: context})
	}
	for i, context := range contexts {
		assert.Equal(t, context, store.Get(refs[i]).Context)
	}
}

func TestRecordStoreWithVaryingFieldNamesContextsAndOrder(t *testing.T) {
	const n = 20000 // enough for several blocks
	header := []string{"i", "text"}
	padding := strings.Repeat("x", 50)

	makeInput := func(i int) *RecordAndContext {
		record := recordForStoreTest("i", mlrval.FromInt(int64(i)), "text", mlrval.FromDeferredType(padding))
		switch i % 4 {
		case 1:
			record = recordForStoreTest("text", mlrval.FromDeferredType(padding), "i", mlrval.FromInt(int64(i)))
		case 2:
			record = recordForStoreTest()
		case 3:
			// One record larger than a block
			if i == 10003 {
				record.PutReference("big", mlrval.FromString(strings.Repeat("y", 3*recordStoreBlockSize)))
			}
		}
		context := Context{FILENAME: "first", FILENUM: 1, NR: int64(i + 1), FNR: int64(i + 1)}
		if i >= n/2 {
			context = Context{
				FILENAME: "second", FILENUM: 2, NR: int64(i + 1), FNR: int64(i + 1 - n/2), HeaderFieldNames: header,
			}
		}
		return &RecordAndContext{Record: record, Context: context}
	}

	store := NewRecordStore()
	refs := make([]RecordRef, n)
	for i := range n {
		refs[i] = store.Add(makeInput(i))
	}
	assert.Greater(t, len(store.blocks), 3)
	assert.Len(t, store.contexts, 2)

	for i := n - 1; i >= 0; i-- {
		expected := makeInput(i)
		actual := store.Get(refs[i])
		if expected.Context.NR != actual.Context.NR || expected.Record.String() != actual.Record.String() {
			t.Fatalf("record %d differs", i)
		}
		assert.Equal(t, expected.Context, actual.Context)
	}
}
