func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}

	
	seen := make(map[rune]int, len(s))
	for _, v := range s {
		seenValue, ok := seen[v]
		if ok {
			seen[v] =  seenValue+1
			continue
		}

		seen[v] = 1
	}

	for _, v := range t {
		seenValue, ok := seen[v]
		if !ok {
			return false
		}

		if seenValue == 0 {
			return false
		}

		seen[v] = seenValue-1
	}

	return true
}
