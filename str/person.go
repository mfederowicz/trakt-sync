package str

// Person represents JSON person object
type Person struct {
	Name               *string    `json:"name,omitempty"`
	IDs                *IDs       `json:"ids,omitempty"`
	SocialIDs          *SocialIDs `json:"social_ids,omitempty"`
	Biography          *string    `json:"biography,omitempty"`
	Summary            *string    `json:"summary,omitempty"`
	Birthday           *string    `json:"birthday,omitempty"`
	Height             *float64   `json:"height,omitempty"`
	Death              *string    `json:"death,omitempty"`
	Birthplace         *string    `json:"birthplace,omitempty"`
	Homepage           *string    `json:"homepage,omitempty"`
	Gender             *string    `json:"gender,omitempty"`
	KnownForDepartment *string    `json:"known_for_department,omitempty"`
	UpdatedAt          *Timestamp `json:"updated_at,omitempty"`
	Followable         *bool      `json:"followable,omitempty"`
	CollectedAt        *Timestamp `json:"collected_at,omitempty"`
	HiddenAt           *Timestamp `json:"hidden_at,omitempty"`
}

func (p Person) String() string {
	return Stringify(p)
}

// UpdateCollectedData update meta data of object
func (p *Person) UpdateCollectedData(item *ExportlistItem) {
	p.CollectedAt = item.CollectedAt.UTC()
}
