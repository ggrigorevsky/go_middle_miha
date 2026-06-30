package leet

//https://leetcode.com/problems/remove-element?envType=problem-list-v2&envId=array

func removeElement(nums []int, val int) int {
	k := 0
	for i := 0; i < len(nums); i++ {
		if nums[i] != val {
			nums[k] = nums[i]
			k++
		}
	}
	return k
}

// отлично
