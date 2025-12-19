package backtracking

/*
Combination Sum

问题描述：
给你一个无重复元素的整数数组 candidates 和一个目标整数 target，
找出 candidates 中可以使数字和为目标数 target 的所有不同组合，并以列表形式返回。
你可以按任意顺序返回这些组合。
candidates 中的同一个数字可以无限制重复被选取。

算法思路：
DFS：
1. 使用深度优先搜索生成所有可能的组合
2. 维护一个路径数组记录当前组合
3. 对于每个元素，可以选择多次使用
4. 当路径和等于目标值时，找到一个有效组合
5. 当路径和超过目标值时，剪枝

时间复杂度：
O(N^(T/M))，其中N是数组长度，T是目标值，M是数组中最小元素。

空间复杂度：
O(T/M)，递归调用栈的深度。
*/

// combinationSum 寻找数组中和为目标值的所有组合
func CombinationSum(candidates []int, target int) [][]int {
	// 结果数组
	result := [][]int{}

	// 当前路径
	path := []int{}

	// DFS寻找组合
	dfsCombination(candidates, target, 0, path, &result)

	return result
}

// dfsCombination DFS寻找组合
func dfsCombination(candidates []int, target int, start int, path []int, result *[][]int) {
	// 基本情况：如果目标值为0，找到一个有效组合
	if target == 0 {
		// 将当前路径加入结果数组
		temp := make([]int, len(path))
		copy(temp, path)
		*result = append(*result, temp)
		return
	}

	// 剪枝：如果目标值小于0，直接返回
	if target < 0 {
		return
	}

	// 递归处理每个元素
	for i := start; i < len(candidates); i++ {
		// 选择：将元素加入路径
		path = append(path, candidates[i])

		// 递归：继续寻找组合
		// 注意：传入i而不是i+1，允许重复使用同一元素
		dfsCombination(candidates, target-candidates[i], i, path, result)

		// 撤销选择：将元素从路径中移除
		path = path[:len(path)-1]
	}
}

// CombinationSumVerbose 带有详细注释的版本
func CombinationSumVerbose(candidates []int, target int) [][]int {
	// 结果数组，存储所有和为目标值的组合
	result := [][]int{}

	// 当前路径，记录正在构建的组合
	path := []int{}

	// 调用DFS函数寻找所有组合
	// 从索引0开始处理
	dfsCombinationVerbose(candidates, target, 0, path, &result)

	// 返回结果数组
	return result
}

// dfsCombinationVerbose 带有详细注释的版本
func dfsCombinationVerbose(candidates []int, target int, start int, path []int, result *[][]int) {
	// 基本情况：如果目标值为0，说明找到了一个有效组合
	if target == 0 {
		// 创建当前路径的副本并加入结果数组
		temp := make([]int, len(path))
		copy(temp, path)
		*result = append(*result, temp)
		return
	}

	// 剪枝：如果目标值小于0，说明当前路径无效，直接返回
	if target < 0 {
		return
	}

	// 递归处理每个元素
	// 从start开始，避免重复的组合
	for i := start; i < len(candidates); i++ {
		// 做选择：将当前元素加入路径
		path = append(path, candidates[i])

		// 进入下一层递归
		// 传入i而不是i+1，允许重复使用同一元素
		// 目标值减去当前元素值
		dfsCombinationVerbose(candidates, target-candidates[i], i, path, result)

		// 撤销选择：将当前元素从路径中移除
		// 回溯到上一层状态，尝试其他可能性
		path = path[:len(path)-1]
	}
}

// 示例说明：
// candidates = [2,3,6,7], target = 7
//
// DFS过程：
// 初始状态：path=[], start=0, target=7
//
// 选择元素2：path=[2], start=0, target=5
//   选择元素2：path=[2,2], start=0, target=3
//     选择元素2：path=[2,2,2], start=0, target=1
//       选择元素2：path=[2,2,2,2], start=0, target=-1 (剪枝)
//       选择元素3：path=[2,2,2,3], start=0, target=-2 (剪枝)
//       ...
//     选择元素3：path=[2,2,3], start=1, target=0 (找到组合[2,2,3])
//   选择元素3：path=[2,3], start=1, target=2
//     选择元素2：path=[2,3,2], start=0, target=0 (找到组合[2,3,2]，但会被去重处理)
//   ...
//
// 选择元素7：path=[7], start=3, target=0 (找到组合[7])
//
// 最终结果：[[2,2,3],[7]]
