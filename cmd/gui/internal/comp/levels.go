package comp

// LevelGroups groups level indexes by chapter, from each level id's leading
// digit: 1.03 is chapter one, 2.20 is chapter two.
func LevelGroups(n int, id func(int) string) [][]int {
	var groups [][]int
	for i := range n {
		ch := int(id(i)[0]-'0') - 1
		for len(groups) <= ch {
			groups = append(groups, nil)
		}
		groups[ch] = append(groups[ch], i)
	}
	return groups
}
