package utils

func Filter[T any](input []T, predicate func(T) bool) []T {
	var result = make([]T, 0)
	for _, v := range input {
		if predicate(v) {
			result = append(result, v)
		}
	}
	return result
}
