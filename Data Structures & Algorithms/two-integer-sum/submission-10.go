func twoSum(nums []int, target int) []int {
	m := make(map[int]int)
	for i, v := range nums {
		m[v] = i
	}

	for i, cur := range nums {
		diff := target - cur
		if _, ok := m[diff]; ok && m[diff] != i {
			if m[diff] < i {
				return []int{m[diff], i}
			} else {
				return []int{i, m[diff]}
			}
		}
	}

	return nil
}


// return index yang berbeda, dimana angka i atau angka j jika dijumlahkan sama dengan target

// brute force
// cek setiap kemungkinan -> o(n2)

// hash map

// m[val] = index

// // lookup cur

// m[target - cur]

