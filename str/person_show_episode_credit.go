package str

// PersonShowEpisodeCredit represents JSON episode a person is credited on for one show: acting roles in
// characters, crew jobs by department in jobs (for example "directing": ["Director"])
type PersonShowEpisodeCredit struct {
	Characters []string            `json:"characters"`
	Jobs       map[string][]string `json:"jobs"`
	Episode    *Episode            `json:"episode,omitempty"`
}

func (p PersonShowEpisodeCredit) String() string {
	return Stringify(p)
}
