package backtracking

/*
Subsets

问题描述：
给你一个整数数组 nums，数组中的元素互不相同。返回该数组所有可能的子集（幂集）。
解集不能包含重复的子集。你可以按任意顺序返回解集。

算法思路：
回溯：
1. 使用回溯算法生成所有可能的子集
2. 维护一个路径数组记录当前子集
3. 对于每个元素，有两种选择：包含在子集中或不包含在子集中
4. 当处理完所有元素时，找到一个完整子集

时间复杂度：
O(2^n)，其中n是数组长度。

空间复杂度：
O(n)，递归调用栈的深度。
*/

// subsets 生成数组的所有子集
func Subsets(nums []int) [][]int {
	// 结果数组
	result := [][]int{}

	// 当前路径
	path := []int{}

	// 回溯生成子集
	backtrackSubsets(nums, 0, path, &result)

	return result
}

// backtrackSubsets 回溯生成子集
func backtrackSubsets(nums []int, start int, path []int, result *[][]int) {
	// 将当前路径加入结果数组
	// 注意：每次递归都要将当前路径加入结果，而不只是在基本情况下
	temp := make([]int, len(path))
	copy(temp, path)
	*result = append(*result, temp)

	// 递归处理剩余元素
	for i := start; i < len(nums); i++ {
		// 选择：将元素加入路径
		path = append(path, nums[i])

		// 递归：继续生成子集
		backtrackSubsets(nums, i+1, path, result)

		// 撤销选择：将元素从路径中移除
		path = path[:len(path)-1]
	}
}

// SubsetsVerbose 带有详细注释的版本
func SubsetsVerbose(nums []int) [][]int {
	// 结果数组，存储所有可能的子集
	result := [][]int{}

	// 当前路径，记录正在构建的子集
	path := []int{}

	// 调用回溯函数生成所有子集
	// 从索引0开始处理
	backtrackSubsetsVerbose(nums, 0, path, &result)

	// 返回结果数组
	return result
}

// backtrackSubsetsVerbose 带有详细注释的版本
func backtrackSubsetsVerbose(nums []int, start int, path []int, result *[][]int) {
	// 将当前路径加入结果数组
	// 这是关键点：每次递归都要将当前路径加入结果
	// 因为每个路径都代表一个有效的子集
	temp := make([]int, len(path))
	copy(temp, path)
	*result = append(*result, temp)

	// 递归处理剩余元素
	// 从start开始，避免重复的子集
	for i := start; i < len(nums); i++ {
		// 做选择：将当前元素加入路径
		path = append(path, nums[i])

		// 进入下一层递归
		// 从下一个元素开始处理，避免重复
		backtrackSubsetsVerbose(nums, i+1, path, result)

		// 撤销选择：将当前元素从路径中移除
		// 回溯到上一层状态，尝试其他可能性
		path = path[:len(path)-1]
	}
}

// 另一种实现方式：选择/不选择
func SubsetsChoice(nums []int) [][]int {
	result := [][]int{}
	path := []int{}

	backtrackChoice(nums, 0, path, &result)

	return result
}

// backtrackChoice 通过选择/不选择的方式生成子集
func backtrackChoice(nums []int, index int, path []int, result *[][]int) {
	// 基本情况：处理完所有元素
	if index == len(nums) {
		// 将当前路径加入结果数组
		temp := make([]int, len(path))
		copy(temp, path)
		*result = append(*result, temp)
		return
	}

	// 选择1：不包含当前元素
	backtrackChoice(nums, index+1, path, result)

	// 选择2：包含当前元素
	path = append(path, nums[index])
	backtrackChoice(nums, index+1, path, result)
	path = path[:len(path)-1] // 撤销选择
}

// 示例说明：
// nums = [1,2,3]
//
// 回溯过程（第一种实现方式）：
// 初始状态：path=[], start=0
// 将[]加入结果
//
// 处理元素1：path=[1], start=1
// 将[1]加入结果
//   处理元素2：path=[1,2], start=2
//   将[1,2]加入结果
//     处理元素3：path=[1,2,3], start=3
//     将[1,2,3]加入结果
//   回溯到path=[1], start=1
//   处理元素3：path=[1,3], start=3
//   将[1,3]加入结果
// 回溯到path=[], start=0
//
// 处理元素2：path=[2], start=2
// 将[2]加入结果
//   处理元素3：path=[2,3], start=3
//   将[2,3]加入结果
// 回溯到path=[], start=0
//
// 处理元素3：path=[3], start=3
// 将[3]加入结果
//
// 最终结果：[[],[1],[1,2],[1,2,3],[1,3],[2],[2,3],[3]]
