package str

// Collaborations represents JSON collaborations object of the user last activities
type Collaborations struct {
	UpdatedAt *Timestamp `json:"updated_at,omitempty"`
}

func (c Collaborations) String() string {
	return Stringify(c)
}
