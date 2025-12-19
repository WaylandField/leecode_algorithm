package greedy

/*
Gas Station

问题描述：
在一条环路上有 n 个加油站，其中第 i 个加油站有汽油 gas[i] 升。
你有一辆油箱容量无限的汽车，从第 i 个加油站开往第 i+1 个加油站需要消耗汽油 cost[i] 升。
你从其中的一个加油站出发，开始时油箱为空。
给定两个整数数组 gas 和 cost，如果你可以按顺序绕环路行驶一周，则返回出发时加油站的编号，否则返回 -1。
如果存在解，则保证它是唯一的。

算法思路：
贪心：
1. 如果总油量小于总消耗量，肯定无法绕行一周
2. 如果能绕行一周，从某个站点开始一定能完成
3. 遍历所有站点，维护当前油量和起始站点
4. 如果当前油量为负数，说明从起始站点无法到达当前站点，更新起始站点

时间复杂度：
O(N)，其中N是加油站数量。

空间复杂度：
O(1)，只使用了常数额外空间。
*/

// canCompleteCircuit 判断是否能绕环路行驶一周
func CanCompleteCircuit(gas []int, cost []int) int {
	// 计算总油量和总消耗量
	totalGas := 0
	totalCost := 0

	// 当前油量
	currentGas := 0

	// 起始站点
	start := 0

	// 遍历所有加油站
	for i := 0; i < len(gas); i++ {
		totalGas += gas[i]
		totalCost += cost[i]

		// 计算从加油站i出发后的油量变化
		currentGas += gas[i] - cost[i]

		// 如果当前油量为负数，说明从起始站点无法到达当前站点
		if currentGas < 0 {
			// 更新起始站点为下一个站点
			start = i + 1
			// 重置当前油量
			currentGas = 0
		}
	}

	// 如果总油量小于总消耗量，无法绕行一周
	if totalGas < totalCost {
		return -1
	}

	return start
}

// CanCompleteCircuitVerbose 带有详细注释的版本
func CanCompleteCircuitVerbose(gas []int, cost []int) int {
	// 计算总油量和总消耗量
	// 这两个变量用于判断是否存在解决方案
	totalGas := 0
	totalCost := 0

	// 当前油量
	// 记录从起始站点出发后当前的油量
	currentGas := 0

	// 起始站点
	// 记录可能的起始站点
	start := 0

	// 遍历所有加油站
	for i := 0; i < len(gas); i++ {
		// 累加总油量和总消耗量
		totalGas += gas[i]
		totalCost += cost[i]

		// 计算从加油站i出发后的油量变化
		// 获得gas[i]升油，消耗cost[i]升油
		currentGas += gas[i] - cost[i]

		// 如果当前油量为负数，说明从起始站点无法到达当前站点
		if currentGas < 0 {
			// 更新起始站点为下一个站点
			// 因为从当前的start到i都无法完成整个环路
			start = i + 1
			// 重置当前油量
			// 从新的起始站点重新开始计算
			currentGas = 0
		}
	}

	// 如果总油量小于总消耗量，无法绕行一周
	// 这是一个必要的判断条件
	if totalGas < totalCost {
		return -1
	}

	// 返回起始站点
	// 如果存在解，根据题意解是唯一的
	return start
}

// 暴力解法（用于对比理解）
func CanCompleteCircuitBruteForce(gas []int, cost []int) int {
	n := len(gas)

	// 尝试每个站点作为起始站点
	for start := 0; start < n; start++ {
		// 当前油量
		currentGas := 0
		// 是否能完成整个环路
		success := true

		// 从起始站点开始绕行一周
		for i := 0; i < n; i++ {
			// 实际站点索引（考虑环路）
			actualIndex := (start + i) % n

			// 在actualIndex站点加油
			currentGas += gas[actualIndex]

			// 从actualIndex站点开往下一个站点
			currentGas -= cost[actualIndex]

			// 如果油量不足，无法继续
			if currentGas < 0 {
				success = false
				break
			}
		}

		// 如果能完成整个环路，返回起始站点
		if success {
			return start
		}
	}

	// 无法完成整个环路
	return -1
}

// 示例说明：
// gas = [1,2,3,4,5], cost = [3,4,5,1,2]
//
// 计算过程：
// i=0: gas[0]=1, cost[0]=3
// totalGas=1, totalCost=3
// currentGas=1-3=-2 < 0
// 更新start=1, currentGas=0
//
// i=1: gas[1]=2, cost[1]=4
// totalGas=3, totalCost=7
// currentGas=2-4=-2 < 0
// 更新start=2, currentGas=0
//
// i=2: gas[2]=3, cost[2]=5
// totalGas=6, totalCost=12
// currentGas=3-5=-2 < 0
// 更新start=3, currentGas=0
//
// i=3: gas[3]=4, cost[3]=1
// totalGas=10, totalCost=13
// currentGas=4-1=3 >= 0
//
// i=4: gas[4]=5, cost[4]=2
// totalGas=15, totalCost=15
// currentGas=3+5-2=6 >= 0
//
// totalGas=15 >= totalCost=15
// 返回start=3
