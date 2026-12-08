package str

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

// The API leaves cleanup_reasons out, or sends null, unless the watchlist is sorted by cleanup; the field stays out of the export.
func TestExportlistItemNullCleanupReasons(t *testing.T) {
	for _, in := range []string{`{"rank":1,"type":"movie"}`, `{"rank":1,"type":"movie","cleanup_reasons":null}`} {
		item := &ExportlistItem{}
		assert.NoError(t, json.Unmarshal([]byte(in), item))
		assert.Nil(t, item.CleanupReasons)
		out, err := json.Marshal(item)
		assert.NoError(t, err)
		assert.JSONEq(t, `{"rank":1,"type":"movie"}`, string(out))
	}
}

func TestCleanupReasonString(t *testing.T) {
	assert.Equal(t, `str.CleanupReason{Type:"age", Years:6}`, CleanupReason{Type: String("age"), Years: Int(6)}.String())
}
