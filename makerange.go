package student

func MakeRange(min, max int) []int {
	if min >= max {
		return nil
	}
	size := max - min
	result := make([]int, size) // allocate slice with exact length
	for i := 0; i < size; i++ {
		result[i] = min + i
	}
	return result
}
