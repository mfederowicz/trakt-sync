package str

// PeopleActivities represents JSON people object of the user last activities
type PeopleActivities struct {
	FollowedAt *Timestamp `json:"followed_at,omitempty"`
	HiddenAt   *Timestamp `json:"hidden_at,omitempty"`
}

func (p PeopleActivities) String() string {
	return Stringify(p)
}
