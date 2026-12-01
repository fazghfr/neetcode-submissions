func topKFrequent(nums []int, k int) []int {
	freq := make(map[int]int)
	var keys []int
	for _, v := range nums {
		if _, ok := freq[v]; !ok {
			keys = append(keys, v)
		}
		freq[v]++
	}

	sort.Slice(keys, func(i, j int) bool {
		return freq[keys[i]] >= freq[keys[j]]
	})

	return keys[:k]
}

// frequency map populatio
// key as the number, value as the frequency

// sort by value 

// cut by k