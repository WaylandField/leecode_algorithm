package stack

/*
Asteroid Collision

问题描述：
给定一个整数数组 asteroids，表示在同一行的小行星。
对于数组中的每一个元素，其绝对值表示小行星的大小，正负表示小行星的移动方向
（正表示向右移动，负表示向左移动）。每一颗小行星以相同的速度移动。
找出碰撞后剩下的所有小行星。碰撞规则：
- 两个小行星相互碰撞，较小的小行星会爆炸。
- 如果两颗小行星大小相同，则两颗小行星都会爆炸。
- 两颗移动方向相同的小行星，永远不会发生碰撞。

算法思路：
使用栈模拟小行星碰撞过程：
1. 遍历小行星数组
2. 对于每个小行星：
   - 如果是向右移动（正数）或栈为空，直接入栈
   - 如果是向左移动（负数），需要检查是否会发生碰撞：
     * 如果栈顶是向右移动的小行星，会发生碰撞
     * 比较小行星大小，决定哪颗爆炸
     * 重复此过程直到没有碰撞或当前小行星爆炸
3. 返回栈中剩余的小行星

时间复杂度：
O(N)，其中N是数组长度。每个小行星最多入栈和出栈各一次。

空间复杂度：
O(N)，栈的空间最多为N。
*/

// AsteroidCollision 模拟小行星碰撞
func AsteroidCollision(asteroids []int) []int {
	stack := make([]int, 0)

	for _, asteroid := range asteroids {
		// 标记当前小行星是否还存活
		survived := true

		// 只有当当前小行星向左移动（负数）且栈顶小行星向右移动（正数）时才会发生碰撞
		for survived && len(stack) > 0 && stack[len(stack)-1] > 0 && asteroid < 0 {
			// 发生碰撞，比较大小
			top := stack[len(stack)-1]

			if top < -asteroid {
				// 栈顶小行星较小，爆炸（出栈）
				stack = stack[:len(stack)-1]
			} else if top == -asteroid {
				// 两颗小行星大小相同，都爆炸（出栈）
				stack = stack[:len(stack)-1]
				survived = false
			} else {
				// 当前小行星较小，爆炸（不入栈）
				survived = false
			}
		}

		// 如果当前小行星还存活，入栈
		if survived {
			stack = append(stack, asteroid)
		}
	}

	return stack
}

// AsteroidCollisionVerbose 带有详细注释的版本
func AsteroidCollisionVerbose(asteroids []int) []int {
	// 创建栈用于模拟小行星
	stack := make([]int, 0)

	// 遍历每一颗小行星
	for _, asteroid := range asteroids {
		// 标记当前小行星是否能在碰撞中存活下来
		survived := true

		// 检查是否会发生碰撞
		// 碰撞发生的条件：
		// 1. 栈不为空
		// 2. 栈顶小行星向右移动（正数）
		// 3. 当前小行星向左移动（负数）
		for survived && len(stack) > 0 && stack[len(stack)-1] > 0 && asteroid < 0 {
			// 获取栈顶小行星（即将与当前小行星碰撞的小行星）
			topAsteroid := stack[len(stack)-1]

			// 比较小行星大小（取绝对值）
			if topAsteroid < -asteroid {
				// 栈顶小行星较小，会在碰撞中爆炸
				// 将其从栈中移除
				stack = stack[:len(stack)-1]
				// 当前小行星继续向左移动，可能与其他小行星碰撞
			} else if topAsteroid == -asteroid {
				// 两颗小行星大小相同，会在碰撞中同时爆炸
				// 移除栈顶小行星
				stack = stack[:len(stack)-1]
				// 当前小行星也爆炸，不再存活
				survived = false
			} else {
				// 当前小行星较小，会在碰撞中爆炸
				// 不再存活，不入栈
				survived = false
			}
		}

		// 如果当前小行星在碰撞中存活下来，将其入栈
		if survived {
			stack = append(stack, asteroid)
		}
	}

	// 返回碰撞后剩余的所有小行星
	return stack
}

// 示例说明：
// asteroids = [5,10,-5]
// asteroid=5: stack=[], 向右移动，直接入栈，stack=[5]
// asteroid=10: stack=[5], 向右移动，直接入栈，stack=[5,10]
// asteroid=-5: stack=[5,10], 向左移动，与栈顶10碰撞，|-5|<|10|，-5爆炸，stack=[5,10]
// 结果: [5,10]
//
// asteroids = [8,-8]
// asteroid=8: stack=[], 向右移动，直接入栈，stack=[8]
// asteroid=-8: stack=[8], 向左移动，与栈顶8碰撞，|-8|=|8|，都爆炸，stack=[]
// 结果: []
//
// asteroids = [10,2,-5]
// asteroid=10: stack=[], 向右移动，直接入栈，stack=[10]
// asteroid=2: stack=[10], 向右移动，直接入栈，stack=[10,2]
// asteroid=-5: stack=[10,2], 向左移动，与栈顶2碰撞，|-5|>|2|，2爆炸，stack=[10]
//              继续与栈顶10碰撞，|-5|<|10|，-5爆炸，stack=[10]
// 结果: [10]
