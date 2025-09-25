package student

// Split splits the string s by the separator sep and returns a slice of substrings.
func Split(s, sep string) []string {
	var result []string
	sepLen := len(sep)
	start := 0

	for i := 0; i <= len(s)-sepLen; {
		if s[i:i+sepLen] == sep {
			result = append(result, s[start:i])
			i += sepLen
			start = i
		} else {
			i++
		}
	}
	// Append the last segment after the last separator (or whole string if no separator found)
	result = append(result, s[start:])

	return result
}
