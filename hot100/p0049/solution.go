package p0049

// LeetCode 49. 字母异位词分组
// https://leetcode.cn/problems/group-anagrams/
func groupAnagrams(strs []string) [][]string {
	result := make([][]string, 0, len(strs))
	mp := make(map[[26]int][]string, len(strs))

	for _, str := range strs {
		m := [26]int{}
		for _, c := range str {
			m[c-'a']++
		}
		mp[m] = append(mp[m], str)
	}
	for _, group := range mp {
		result = append(result, group)
	}
	return result
}
