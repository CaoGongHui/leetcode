package p0011

// LeetCode 11. 盛最多水的容器
// https://leetcode.cn/problems/container-with-most-water/
func maxArea(height []int) int {
	// TODO: 左右双指针相向移动，每次移动较短边
	result := 0
	left, right := 0, len(height)-1
	for left < right {
		area := (right - left) * min(height[left], height[right])
		if area > result {
			result = area
		}
		if height[left] < height[right] {
			left++
		} else {
			right--
		}
	}
	return result
}
