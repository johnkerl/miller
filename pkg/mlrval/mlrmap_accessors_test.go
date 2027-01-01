package mlrval

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsEmpty(t *testing.T) {
	mlrmap := NewMlrmap()
	assert.Equal(t, true, mlrmap.IsEmpty())
}

func TestPutReference(t *testing.T) {
	mlrmap := NewMlrmap()
	key1 := "a"
	val1 := FromInt(1)
	mlrmap.PutReference(key1, val1)

	assert.False(t, mlrmap.IsEmpty())

	assert.True(t, mlrmap.Has("a"))
	assert.False(t, mlrmap.Has("b"))
	assert.Equal(t, int64(1), mlrmap.FieldCount)

	read := mlrmap.Get("b")
	assert.Nil(t, read)

	read = mlrmap.Get("a")
	assert.NotNil(t, read)
	intval, ok := read.GetIntValue()
	assert.True(t, ok)
	assert.Equal(t, int64(1), intval)

	key2 := "b"
	val2 := FromBool(true)
	mlrmap.PutReference(key2, val2)

	assert.True(t, mlrmap.Has("a"))
	assert.True(t, mlrmap.Has("b"))
	assert.Equal(t, int64(2), mlrmap.FieldCount)

	read = mlrmap.Get("a")
	assert.NotNil(t, read)
	read = mlrmap.Get("b")
	assert.NotNil(t, read)
}

// TODO: TestPrependReference

func TestRenameToSameKey(t *testing.T) {
	for _, fieldCount := range []int{3, mlrmapHashThreshold} {
		mlrmap := NewMlrmapAsRecord()
		for i := 1; i <= fieldCount; i++ {
			mlrmap.PutReference(strconv.Itoa(i), FromInt(int64(i)))
		}
		before := mlrmap.String()

		assert.True(t, mlrmap.Rename("2", "2"))

		assert.Equal(t, before, mlrmap.String())
		assert.Equal(t, int64(fieldCount), mlrmap.FieldCount)
		assert.True(t, mlrmap.Has("2"))
	}
}

func TestGetKeysExcept(t *testing.T) {
	mlrmap := NewMlrmap()
	mlrmap.PutReference("a", FromInt(1))
	mlrmap.PutReference("b", FromInt(2))

	exceptions := make(map[string]bool)
	exceptions["x"] = true
	exceptions["y"] = true

	assert.Equal(t, mlrmap.GetKeys(), []string{"a", "b"})
	assert.Equal(t, mlrmap.GetKeysExcept(exceptions), []string{"a", "b"})

	exceptions["a"] = true
	assert.Equal(t, mlrmap.GetKeysExcept(exceptions), []string{"b"})

	exceptions["b"] = true
	assert.Equal(t, mlrmap.GetKeysExcept(exceptions), []string{})
}

func TestSelectedValueGroupingKeys(t *testing.T) {
	fields := []string{"a", "b"}
	seen := make(map[string]bool)
	for _, pair := range [][2]string{
		{"a,b", "c"}, {"a", "b,c"},
		{",", ""}, {"", ","},
		{"a\x00b", "c"}, {"a", "b\x00c"},
	} {
		record := NewMlrmap()
		record.PutReference("a", FromString(pair[0]))
		record.PutReference("b", FromString(pair[1]))

		key, ok := record.GetSelectedValuesJoined(fields)
		assert.True(t, ok)
		assert.False(t, seen[key], "duplicate key for %q", pair)
		seen[key] = true

		otherKey, values, ok := record.GetSelectedValuesAndJoined(fields)
		assert.True(t, ok)
		assert.Equal(t, key, otherKey)
		assert.Equal(t, pair[0], values[0].String())
		assert.Equal(t, pair[1], values[1].String())
	}
}

func TestJoinedGroupingKeys(t *testing.T) {
	seen := make(map[string]map[string]bool)
	for _, pair := range [][2]string{
		{"a,b", "c"}, {"a", "b,c"},
		{",", ""}, {"", ","},
	} {
		byValue := NewMlrmap()
		byValue.PutReference("a", FromString(pair[0]))
		byValue.PutReference("b", FromString(pair[1]))
		byValue.PutReference("x", FromString("x"))

		byKey := NewMlrmap()
		byKey.PutReference(pair[0], FromString("v"))
		byKey.PutReference(pair[1], FromString("v"))
		byKey.PutReference("x", FromString("x"))

		for name, key := range map[string]string{
			"GetValuesJoined":       byValue.GetValuesJoined(),
			"GetValuesJoinedExcept": byValue.GetValuesJoinedExcept(byValue.GetEntry("x")),
			"GetKeysJoined":         byKey.GetKeysJoined(),
			"GetKeysJoinedExcept":   byKey.GetKeysJoinedExcept(byKey.GetEntry("x")),
		} {
			if seen[name] == nil {
				seen[name] = make(map[string]bool)
			}
			assert.False(t, seen[name][key], "%s: duplicate key for %q", name, pair)
			seen[name][key] = true
		}
	}
}
