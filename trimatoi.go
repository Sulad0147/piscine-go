package student

func TrimAtoi(s string) int {
	result := 0
	sign := 1
	digitFound := false

	for _, ch := range s {
		if ch == '-' && !digitFound {
			sign = -1
		} else if ch == '+' && !digitFound {
			sign = 1
		} else if ch >= '0' && ch <= '9' {
			digitFound = true
			result = result*10 + int(ch-'0')
		}
	}

	if !digitFound {
		return 0
	}

	return result * sign
}
