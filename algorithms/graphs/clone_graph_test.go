package graphs
package graphs

import (
	"reflect"
	"testing"
)

func TestCloneGraph(t *testing.T) {
	// Test case 1: Empty graph
	t.Run("Empty graph", func(t *testing.T) {
		result := CloneGraph(nil)
		if result != nil {
			t.Errorf("CloneGraph(nil) = %v, expected nil", result)
		}
	})

	// Test case 2: Single node
	t.Run("Single node", func(t *testing.T) {
		node := &Node{Val: 1, Neighbors: []*Node{}}
		result := CloneGraph(node)
		
		if result == nil {
			t.Errorf("CloneGraph(single node) returned nil")
			return
		}
		
		if result.Val != 1 {
			t.Errorf("CloneGraph(single node).Val = %d, expected 1", result.Val)
		}
		
		if len(result.Neighbors) != 0 {
			t.Errorf("CloneGraph(single node) has %d neighbors, expected 0", len(result.Neighbors))
		}
		
		// Check that it's a different node
		if result == node {
			t.Errorf("CloneGraph did not create a new node")
		}
	})

	// Test case 3: Two connected nodes
	t.Run("Two connected nodes", func(t *testing.T) {
		// Create nodes
		node1 := &Node{Val: 1, Neighbors: []*Node{}}
		node2 := &Node{Val: 2, Neighbors: []*Node{}}
		
		// Connect them
		node1.Neighbors = append(node1.Neighbors, node2)
		node2.Neighbors = append(node2.Neighbors, node1)
		
		result := CloneGraph(node1)
		
		if result == nil {
			t.Errorf("CloneGraph(two connected nodes) returned nil")
			return
		}
		
		if result.Val != 1 {
			t.Errorf("CloneGraph(two connected nodes).Val = %d, expected 1", result.Val)
		}
		
		if len(result.Neighbors) != 1 {
			t.Errorf("CloneGraph(two connected nodes) has %d neighbors, expected 1", len(result.Neighbors))
			return
		}
		
		neighbor := result.Neighbors[0]
		if neighbor.Val != 2 {
			t.Errorf("CloneGraph(two connected nodes).Neighbors[0].Val = %d, expected 2", neighbor.Val)
		}
		
		// Check that neighbors reference each other
		if len(neighbor.Neighbors) != 1 {
			t.Errorf("Clone neighbor has %d neighbors, expected 1", len(neighbor.Neighbors))
			return
		}
		
		if neighbor.Neighbors[0] != result {
			t.Errorf("Clone neighbors don't reference each other correctly")
		}
		
		// Check that cloned nodes are different from original
		if result == node1 || neighbor == node2 {
			t.Errorf("CloneGraph did not create new nodes")
		}
	})
}

func TestCloneGraphVerbose(t *testing.T) {
	t.Run("Empty graph", func(t *testing.T) {
		result := CloneGraphVerbose(nil)
		if result != nil {
			t.Errorf("CloneGraphVerbose(nil) = %v, expected nil", result)
		}
	})
}

func TestCloneGraphBFS(t *testing.T) {
	t.Run("Empty graph", func(t *testing.T) {
		result := CloneGraphBFS(nil)
		if result != nil {
			t.Errorf("CloneGraphBFS(nil) = %v, expected nil", result)
		}
	})
}