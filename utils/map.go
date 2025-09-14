package utils

func Keys[T comparable, V any](mapStruct map[T]V) []T {
	keys := make([]T, 0, len(mapStruct))

	for k, _ := range mapStruct {
		keys = append(keys, k)
	}

	return keys
}
