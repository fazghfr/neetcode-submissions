func maxArea(heights []int) int {
	l := 0
	r := len(heights) - 1

	ans := 0
	for l < r {
		w := min(heights[l], heights[r])
		volume := (r - l) * w

		ans = max(ans, volume)

		if heights[r] < heights[l] {
			r--
		} else {
			l++
		}
	}


	return ans
}

// left and right pointer
// calculate, compare to max
// shift the smaller wall