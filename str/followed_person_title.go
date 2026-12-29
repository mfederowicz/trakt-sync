package str

// FollowedPersonTitle represents JSON upcoming title object: a movie or show that is not out yet, with the followed
// people credited on it. Type (movie or show) says which of Movie and Show is set.
type FollowedPersonTitle struct {
	Type   *string                `json:"type,omitempty"`
	Movie  *Movie                 `json:"movie,omitempty"`
	Show   *Show                  `json:"show,omitempty"`
	People []*FollowedPersonRoles `json:"people"`
}

func (f FollowedPersonTitle) String() string {
	return Stringify(f)
}
