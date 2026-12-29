package str

// RecommendedPeople represents JSON recommended people object. Source is taste when the list is based on what the user
// watched, and popular when there is too little history.
type RecommendedPeople struct {
	Source *string              `json:"source,omitempty"`
	People []*RecommendedPerson `json:"people"`
}

func (r RecommendedPeople) String() string {
	return Stringify(r)
}
