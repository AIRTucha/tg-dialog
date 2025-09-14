package utils

// Contains checks is value belongs to a collection
func Contains[T comparable](values []T, searchValue T) bool {
	for _, value := range values {
		if value == searchValue {
			return true
		}
	}
	return false
}
