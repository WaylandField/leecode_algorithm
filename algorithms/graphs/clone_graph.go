package graphs

/*
Clone Graph

问题描述：
给你无向连通图中一个节点的引用，请你返回该图的深拷贝（克隆）。
图中的每个节点都包含它的值 val（int）和其邻居的列表（list[Node]）。

算法思路：
DFS + Map：
1. 使用DFS遍历原图
2. 使用HashMap存储原节点与克隆节点的映射关系
3. 对于每个节点，先创建克隆节点
4. 然后递归克隆所有邻居节点
5. 建立克隆节点之间的连接关系

时间复杂度：
O(N + M)，其中N是节点数，M是边数。

空间复杂度：
O(N)，HashMap和递归调用栈的空间。
*/

// Node 图节点定义
type Node struct {
	Val       int
	Neighbors []*Node
}

// cloneGraph 克隆图
func CloneGraph(node *Node) *Node {
	// 边界检查
	if node == nil {
		return nil
	}

	// HashMap存储原节点与克隆节点的映射关系
	visited := make(map[*Node]*Node)

	// DFS克隆图
	return dfsClone(node, visited)
}

// dfsClone DFS克隆图
func dfsClone(node *Node, visited map[*Node]*Node) *Node {
	// 如果节点已访问过，直接返回对应的克隆节点
	if cloned, exists := visited[node]; exists {
		return cloned
	}

	// 创建克隆节点
	cloned := &Node{Val: node.Val, Neighbors: []*Node{}}

	// 将原节点与克隆节点的映射关系存入HashMap
	visited[node] = cloned

	// 递归克隆所有邻居节点
	for _, neighbor := range node.Neighbors {
		cloned.Neighbors = append(cloned.Neighbors, dfsClone(neighbor, visited))
	}

	return cloned
}

// CloneGraphVerbose 带有详细注释的版本
func CloneGraphVerbose(node *Node) *Node {
	// 边界检查：如果输入节点为空，直接返回空
	if node == nil {
		return nil
	}

	// HashMap存储原节点与克隆节点的映射关系
	// key: 原节点, value: 对应的克隆节点
	visited := make(map[*Node]*Node)

	// 调用DFS函数克隆图
	return dfsCloneVerbose(node, visited)
}

// dfsCloneVerbose 带有详细注释的版本
func dfsCloneVerbose(node *Node, visited map[*Node]*Node) *Node {
	// 如果节点已访问过，直接返回对应的克隆节点
	// 这一步很重要，避免重复克隆和无限递归
	if cloned, exists := visited[node]; exists {
		return cloned
	}

	// 创建克隆节点，值与原节点相同，邻居列表为空
	cloned := &Node{Val: node.Val, Neighbors: []*Node{}}

	// 将原节点与克隆节点的映射关系存入HashMap
	// 这一步要在递归调用之前完成，避免在循环引用时出现无限递归
	visited[node] = cloned

	// 递归克隆所有邻居节点
	// 遍历原节点的所有邻居
	for _, neighbor := range node.Neighbors {
		// 递归克隆邻居节点，并将克隆的邻居节点添加到克隆节点的邻居列表中
		cloned.Neighbors = append(cloned.Neighbors, dfsCloneVerbose(neighbor, visited))
	}

	// 返回克隆节点
	return cloned
}

// BFS实现版本
func CloneGraphBFS(node *Node) *Node {
	if node == nil {
		return nil
	}

	// HashMap存储原节点与克隆节点的映射关系
	visited := make(map[*Node]*Node)

	// 创建起始节点的克隆节点
	cloned := &Node{Val: node.Val, Neighbors: []*Node{}}
	visited[node] = cloned

	// 创建队列存储待处理的节点
	queue := []*Node{node}

	// BFS遍历
	for len(queue) > 0 {
		// 取出队列头部节点
		current := queue[0]
		queue = queue[1:]

		// 遍历当前节点的所有邻居
		for _, neighbor := range current.Neighbors {
			// 如果邻居节点尚未克隆，创建克隆节点并加入队列
			if _, exists := visited[neighbor]; !exists {
				visited[neighbor] = &Node{Val: neighbor.Val, Neighbors: []*Node{}}
				queue = append(queue, neighbor)
			}

			// 建立克隆节点之间的连接关系
			visited[current].Neighbors = append(visited[current].Neighbors, visited[neighbor])
		}
	}

	return cloned
}

// 示例说明：
// 原图结构：
// 1 --- 2
// |     |
// 4 --- 3
//
// 节点1的邻居：[2,4]
// 节点2的邻居：[1,3]
// 节点3的邻居：[2,4]
// 节点4的邻居：[1,3]
//
// DFS克隆过程：
// 1. 从节点1开始，创建克隆节点1'
// 2. 将节点1与1'的映射关系存入HashMap
// 3. 递归克隆节点1的邻居节点2和4
// 4. 克隆节点2：创建克隆节点2'，存入HashMap，递归克隆邻居节点1和3
// 5. 克隆节点1时发现已在HashMap中，直接返回1'
// 6. 克隆节点3：创建克隆节点3'，存入HashMap，递归克隆邻居节点2和4
// 7. 克隆节点4：创建克隆节点4'，存入HashMap，递归克隆邻居节点1和3
//
// 最终得到完整的克隆图，结构与原图相同但节点是全新的
