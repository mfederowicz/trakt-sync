package str

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

// The contract always sends characters and jobs; an empty one (crew only, or acting only) stays in the export.
func TestPersonShowEpisodeCreditKeepsEmptyCredits(t *testing.T) {
	for _, in := range []string{
		`{"characters":[],"jobs":{"directing":["Director"]},"episode":{"season":3,"number":7}}`,
		`{"characters":["Walter White"],"jobs":{},"episode":{"season":1,"number":1}}`,
	} {
		credit := &PersonShowEpisodeCredit{}
		assert.NoError(t, json.Unmarshal([]byte(in), credit))
		out, err := json.Marshal(credit)
		assert.NoError(t, err)
		assert.JSONEq(t, in, string(out))
	}
}

func TestPersonShowEpisodeCreditString(t *testing.T) {
	credit := PersonShowEpisodeCredit{Characters: []string{"Walter White"}, Episode: &Episode{Season: Int(1), Number: Int(1)}}
	assert.Contains(t, credit.String(), `Characters:["Walter White"]`)
}
