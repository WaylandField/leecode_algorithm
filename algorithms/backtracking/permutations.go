package backtracking

/*
Permutations

问题描述：
给定一个不含重复数字的数组 nums，返回其所有可能的全排列。你可以按任意顺序返回答案。

算法思路：
回溯：
1. 使用回溯算法生成所有可能的排列
2. 维护一个路径数组记录当前排列
3. 维护一个访问标记数组记录每个元素是否已被使用
4. 当路径长度等于数组长度时，找到一个完整排列
5. 递归处理每个未被使用的元素

时间复杂度：
O(n!)，其中n是数组长度。

空间复杂度：
O(n)，递归调用栈的深度。
*/

// permute 生成数组的所有全排列
func Permute(nums []int) [][]int {
	// 结果数组
	result := [][]int{}

	// 当前路径
	path := []int{}

	// 访问标记数组
	used := make([]bool, len(nums))

	// 回溯生成排列
	backtrack(nums, path, used, &result)

	return result
}

// backtrack 回溯生成排列
func backtrack(nums []int, path []int, used []bool, result *[][]int) {
	// 基本情况：如果路径长度等于数组长度，找到一个完整排列
	if len(path) == len(nums) {
		// 将当前路径加入结果数组
		temp := make([]int, len(path))
		copy(temp, path)
		*result = append(*result, temp)
		return
	}

	// 递归处理每个未被使用的元素
	for i := 0; i < len(nums); i++ {
		// 如果元素已被使用，跳过
		if used[i] {
			continue
		}

		// 选择：将元素加入路径
		path = append(path, nums[i])
		used[i] = true

		// 递归：继续生成排列
		backtrack(nums, path, used, result)

		// 撤销选择：将元素从路径中移除
		path = path[:len(path)-1]
		used[i] = false
	}
}

// PermuteVerbose 带有详细注释的版本
func PermuteVerbose(nums []int) [][]int {
	// 结果数组，存储所有可能的排列
	result := [][]int{}

	// 当前路径，记录正在构建的排列
	path := []int{}

	// 访问标记数组，记录每个元素是否已被使用
	// used[i]为true表示nums[i]已被使用
	used := make([]bool, len(nums))

	// 调用回溯函数生成所有排列
	backtrackVerbose(nums, path, used, &result)

	// 返回结果数组
	return result
}

// backtrackVerbose 带有详细注释的版本
func backtrackVerbose(nums []int, path []int, used []bool, result *[][]int) {
	// 基本情况：如果路径长度等于数组长度，说明找到了一个完整排列
	if len(path) == len(nums) {
		// 创建当前路径的副本并加入结果数组
		// 必须创建副本，否则后续操作会影响已加入的路径
		temp := make([]int, len(path))
		copy(temp, path)
		*result = append(*result, temp)
		return
	}

	// 递归处理每个未被使用的元素
	// 遍历数组中的每个元素
	for i := 0; i < len(nums); i++ {
		// 如果元素已被使用，跳过
		if used[i] {
			continue
		}

		// 做选择：将当前元素加入路径
		path = append(path, nums[i])
		used[i] = true

		// 进入下一层递归
		// 继续构建排列的剩余部分
		backtrackVerbose(nums, path, used, result)

		// 撤销选择：将当前元素从路径中移除
		// 回溯到上一层状态，尝试其他可能性
		path = path[:len(path)-1]
		used[i] = false
	}
}

// 示例说明：
// nums = [1,2,3]
//
// 回溯过程：
// 初始状态：path=[], used=[false,false,false]
//
// 选择1：path=[1], used=[true,false,false]
//   选择2：path=[1,2], used=[true,true,false]
//     选择3：path=[1,2,3], used=[true,true,true]
//       找到排列[1,2,3]，回溯
//     撤销选择3：path=[1,2], used=[true,true,false]
//   撤销选择2：path=[1], used=[true,false,false]
//   选择3：path=[1,3], used=[true,false,true]
//     选择2：path=[1,3,2], used=[true,true,true]
//       找到排列[1,3,2]，回溯
//     撤销选择2：path=[1,3], used=[true,false,true]
//   撤销选择3：path=[1], used=[true,false,false]
// 撤销选择1：path=[], used=[false,false,false]
//
// 选择2：path=[2], used=[false,true,false]
//   ...
//
// 最终结果：[[1,2,3],[1,3,2],[2,1,3],[2,3,1],[3,1,2],[3,2,1]]
