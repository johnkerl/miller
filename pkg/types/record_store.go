package types

import (
	"encoding/binary"

	"github.com/johnkerl/miller/v6/pkg/mlrval"
)

// recordStoreBlockSize is a compromise between unused space at the end of a
// block, and number of blocks.
const recordStoreBlockSize = 256 * 1024

// RecordStore holds records and their contexts in compact form, for verbs which
// need all records before they can emit any. See mlrval.RecordPacker. There is
// no way to remove a record.
type RecordStore struct {
	packer   *mlrval.RecordPacker
	contexts []Context // distinct ones, other than NR and FNR
	blocks   [][]byte
	buffer   []byte
	arena    *mlrval.RecordArena // for Get
}

// recordStoreArenaFields is how many fields' worth of memory Get allocates at a time.
const recordStoreArenaFields = 1024

// RecordRef identifies a record within its RecordStore.
type RecordRef struct {
	block  uint32
	offset uint32
}

func NewRecordStore() *RecordStore {
	return &RecordStore{
		packer: mlrval.NewRecordPacker(),
		arena:  mlrval.NewRecordArena(recordStoreArenaFields),
	}
}

// Add puts a record and its context into the store. The caller gives up the
// original.
func (store *RecordStore) Add(rac *RecordAndContext) RecordRef {
	n := len(store.contexts)
	if n == 0 || !sameExceptRecordNumbers(&store.contexts[n-1], &rac.Context) {
		store.contexts = append(store.contexts, rac.Context)
		n++
	}

	buffer := store.buffer[:0]
	buffer = binary.AppendUvarint(buffer, uint64(n-1))
	buffer = binary.AppendVarint(buffer, rac.Context.NR)
	buffer = binary.AppendVarint(buffer, rac.Context.FNR)
	buffer = store.packer.Append(buffer, rac.Record)
	store.buffer = buffer

	need := binary.MaxVarintLen64 + len(buffer)
	last := len(store.blocks) - 1
	if last < 0 || cap(store.blocks[last])-len(store.blocks[last]) < need {
		store.blocks = append(store.blocks, make([]byte, 0, max(need, recordStoreBlockSize)))
		last++
	}
	block := store.blocks[last]
	ref := RecordRef{uint32(last), uint32(len(block))}
	block = binary.AppendUvarint(block, uint64(len(buffer)))
	store.blocks[last] = append(block, buffer...)
	return ref
}

// Clear drops all records, so that their memory can be reused while verbs further
// down the chain are still running.
func (store *RecordStore) Clear() {
	*store = *NewRecordStore()
}

// Get returns a record and its context. Get each record at most once, since
// map-valued and array-valued fields aren't copied.
func (store *RecordStore) Get(ref RecordRef) *RecordAndContext {
	data := store.blocks[ref.block][ref.offset:]
	size, n := binary.Uvarint(data)
	data = data[n : n+int(size)]

	contextIndex, n := binary.Uvarint(data)
	data = data[n:]
	rac := &RecordAndContext{Context: store.contexts[contextIndex]}
	rac.Context.NR, n = binary.Varint(data)
	data = data[n:]
	rac.Context.FNR, n = binary.Varint(data)
	data = data[n:]

	rac.Record = store.packer.Unpack(string(data), store.arena)
	return rac
}

func sameExceptRecordNumbers(a, b *Context) bool {
	return a.FILENAME == b.FILENAME &&
		a.FILENUM == b.FILENUM &&
		a.JSONHadBrackets == b.JSONHadBrackets &&
		len(a.HeaderFieldNames) == len(b.HeaderFieldNames) &&
		(len(a.HeaderFieldNames) == 0 || &a.HeaderFieldNames[0] == &b.HeaderFieldNames[0])
}
