package p0003

// LeetCode 3. 无重复字符的最长子串
// https://leetcode.cn/problems/longest-substring-without-repeating-characters/
func lengthOfLongestSubstring(s string) int {
	// TODO: 滑动窗口 + 哈希表（或 [128]int）记录字符最新下标，左指针单调右移
	var maxLength int
	var charIndex [128]int // 记录字符最新下标
	left := 0
	for right := 0; right < len(s); right++ {
		// 只有当上次出现位置在当前窗口内时，才移动左指针
		if prev := charIndex[s[right]]; prev > 0 && prev >= left {
			left = prev
		}

		charIndex[s[right]] = right + 1 // 更新字符最新下标（1-based）
		if right-left+1 > maxLength {
			maxLength = right - left + 1
		}
	}

	return maxLength
}
