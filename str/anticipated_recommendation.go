package str

// AnticipatedRecommendation represents JSON anticipated recommendation: an unreleased movie or show ranked for the user, with its release date (YYYY-MM-DD) when known
// and the followed people credited on it
type AnticipatedRecommendation struct {
	Score          *float64               `json:"score,omitempty"`
	Released       *string                `json:"released,omitempty"`
	Movie          *Movie                 `json:"movie,omitempty"`
	Show           *Show                  `json:"show,omitempty"`
	FollowedPeople []*FollowedPersonRoles `json:"followed_people"`
}

func (a AnticipatedRecommendation) String() string {
	return Stringify(a)
}
