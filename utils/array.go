package utils

// Filter filter string slices based on a predicate function
func Filter[T any](values []T, predicate func(T) bool) []T {
	var outputValue []T
	for _, value := range values {
		if predicate(value) {
			outputValue = append(outputValue, value)
		}
	}
	return outputValue
}

func IndexOf[T comparable](values []T, predicate func(T) bool) *int {
	for index, currentValue := range values {
		if predicate(currentValue) {
			return &index
		}
	}
	return nil
}
