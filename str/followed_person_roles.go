package str

// FollowedPersonRoles represents JSON followed person credited on a title; roles are acting, directing, writing or creating
type FollowedPersonRoles struct {
	Person *Person  `json:"person,omitempty"`
	Roles  []string `json:"roles"`
}

func (f FollowedPersonRoles) String() string {
	return Stringify(f)
}
