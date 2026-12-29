package str

// RecommendedPersonTitle represents JSON title of a recommended person; Type (movie or show) says which of Movie and Show is set
type RecommendedPersonTitle struct {
	Type  *string `json:"type,omitempty"`
	Movie *Movie  `json:"movie,omitempty"`
	Show  *Show   `json:"show,omitempty"`
}

func (r RecommendedPersonTitle) String() string {
	return Stringify(r)
}
