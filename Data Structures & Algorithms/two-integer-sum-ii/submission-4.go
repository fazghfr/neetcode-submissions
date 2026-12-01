func twoSum(numbers []int, target int) []int {
	front := 0
	back := len(numbers) - 1

	for front < back {
		sum := numbers[front] + numbers[back]

		if sum < target {
			front++
		} else if sum > target {
			back--
		} else {
			return []int{front+1, back+1}
		}
	}

	return nil
}

// converging pointer
// front and back

// front is always less than back, so
// note that sum = front + back

// if sum < target, we need more, shift front

// if sum > target, we need less, shift back
