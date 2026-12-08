package str

// CleanupReason represents JSON reason to remove a watchlist item, sent only with the cleanup sort; the fields beside type depend on it
type CleanupReason struct {
	Type    *string  `json:"type,omitempty"`
	Years   *int     `json:"years,omitempty"`
	Source  *string  `json:"source,omitempty"`
	Rating  *float32 `json:"rating,omitempty"`
	Status  *string  `json:"status,omitempty"`
	Seasons *int     `json:"seasons,omitempty"`
	Minutes *int     `json:"minutes,omitempty"`
}

func (c CleanupReason) String() string {
	return Stringify(c)
}
