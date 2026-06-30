package leet

//https://leetcode.com/problems/remove-duplicates-from-sorted-array?envType=problem-list-v2&envId=array

func removeDuplicates(nums []int) int {
	if len(nums) == 0 {
		return 0
	}
	k := 1
	for i := 1; i < len(nums); i++ {
		if nums[i] != nums[i-1] {
			nums[k] = nums[i]
			k++
		}

	}
	return k
}

// отлично
