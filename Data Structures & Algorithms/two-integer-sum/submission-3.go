func twoSum(nums []int, target int) []int {
    valueIndex := make(map[int]int, len(nums))

	for currIdx, value := range nums {
		idx, ok := valueIndex[target-value]
		if ok {
			return []int{idx, currIdx}
		}

		valueIndex[value] = currIdx
	}

	return nil
}
