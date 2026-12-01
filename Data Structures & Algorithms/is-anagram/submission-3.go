func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}

	freq := make(map[rune]int)

	for _, v := range s {
		freq[v]++
	}

	for _, v := range t {
		freq[v]--

		if freq[v] == 0 {
			delete(freq, v)
		}
	}

	if len(freq) != 0 {
		return false
	}

	return true
}

// if length difer, false

// freq[c] populate on s

// depopulate on t, delete on 0

// if any keys exist, return false

// default to true