package str

// FollowedPerson represents JSON followed person object: a person the user follows
type FollowedPerson struct {
	FollowedAt *Timestamp `json:"followed_at,omitempty"`
	Person     *Person    `json:"person,omitempty"`
}

func (f FollowedPerson) String() string {
	return Stringify(f)
}
