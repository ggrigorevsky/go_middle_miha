package leet

//https://leetcode.com/problems/plus-one?envType=problem-list-v2&envId=array

func plusOne(digits []int) []int {
	n := len(digits) - 1
	for i := n; i >= 0; i-- {
		if digits[i] == 9 {
			digits[i] = 0
		} else {
			digits[i]++
			return digits
		}
	}
	dig := make([]int, len(digits)+1)
	dig[0] = 1
	return dig

}
