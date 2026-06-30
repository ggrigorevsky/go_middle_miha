package leet

//https://leetcode.com/problems/two-sum?envType=problem-list-v2&envId=array

func twoSum(nums []int, target int) []int {
	for i, value1 := range nums {
		snums := nums[i+1:]
		for j, value2 := range snums {
			if value1+value2 == target {
				return []int{i, i + 1 + j}
			}
		}
	}
	return nil
}
