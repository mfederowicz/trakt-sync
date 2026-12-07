package str

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

// PersonalList and WatchNowSource keep the contract fields when decoded and encoded again.
func TestListAndWatchNowSourceKeepContractFields(t *testing.T) {
	tests := []struct {
		name string
		in   string
		v    any
	}{
		{name: "list stale origin", in: `{"name":"Imported","stale_origin":{"name":"Some Sync Tool","url":"https://example.com"}}`, v: &PersonalList{}},
		{name: "list stale origin without url", in: `{"name":"Imported","stale_origin":{"name":"Some Sync Tool"}}`, v: &PersonalList{}},
		{name: "list converted to smart list", in: `{"name":"Imported","converted_to":{"ids":{"trakt":42,"slug":"imported"}}}`, v: &PersonalList{}},
		{name: "list display numbers", in: `{"name":"Imported","display_numbers":false,"allow_comments":true}`, v: &PersonalList{}},
		{name: "list total runtime", in: `{"name":"Imported","item_count":3,"total_runtime":412}`, v: &PersonalList{}},
		{name: "list images", in: `{"name":"Imported","images":{"posters":["p1.webp","p2.webp"]}}`, v: &PersonalList{}},
		{name: "watch now source type", in: `{"source":"netflix","name":"Netflix","type":"subscription"}`, v: &WatchNowSource{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.NoError(t, json.Unmarshal([]byte(tt.in), tt.v))
			out, err := json.Marshal(tt.v)
			assert.NoError(t, err)
			assert.JSONEq(t, tt.in, string(out))
		})
	}
}

// The API sends null for a list that is not stale and was not converted, and may send null for total_runtime; the fields stay out of the export.
func TestPersonalListNullStaleOriginAndConvertedTo(t *testing.T) {
	list := &PersonalList{}
	assert.NoError(t, json.Unmarshal([]byte(`{"name":"Mine","stale_origin":null,"converted_to":null,"total_runtime":null}`), list))
	assert.Nil(t, list.StaleOrigin)
	assert.Nil(t, list.ConvertedTo)
	assert.Nil(t, list.TotalRuntime)
	out, err := json.Marshal(list)
	assert.NoError(t, err)
	assert.JSONEq(t, `{"name":"Mine"}`, string(out))
}

func TestListStaleOriginString(t *testing.T) {
	assert.Equal(t, `str.ListStaleOrigin{Name:"Some Sync Tool"}`, ListStaleOrigin{Name: String("Some Sync Tool")}.String())
}
