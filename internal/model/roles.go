package model

type Role struct {
	ID          int
	Name        string
	Description string
}

func HasRole(roles []Role, roleName string) bool {
	for _, role := range roles {
		if role.Name == roleName {
			return true
		}
	}
	return false
}
