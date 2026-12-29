package str

// RecommendedPerson represents JSON recommended person object. Role is acting, directing or making; WatchedCount is the
// number of titles with this person the user has watched, and Titles holds up to four of them.
type RecommendedPerson struct {
	Person       *Person                   `json:"person,omitempty"`
	Role         *string                   `json:"role,omitempty"`
	WatchedCount *int                      `json:"watched_count,omitempty"`
	Titles       []*RecommendedPersonTitle `json:"titles"`
}

func (r RecommendedPerson) String() string {
	return Stringify(r)
}
