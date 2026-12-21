func hasDuplicate(nums []int) bool {
    seen := make(map[int]bool, len(nums))

	for _, value := range nums {
		_, ok := seen[value]
		if ok {
			return true
		}
		seen[value] = true
	}

	return false
}
