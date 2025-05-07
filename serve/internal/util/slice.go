package util

func Remove(slice []string, user string) []string {
	for i, v := range slice {
		if v == user {
			return append(slice[:i], slice[i+1:]...)
		}
	}
	return slice
}
