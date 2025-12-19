package stack

import (
	"testing"
)

func TestMinStack(t *testing.T) {
	// Test the MinStack implementation
	minStack := Constructor()

	// Test push operations
	minStack.Push(-2)
	minStack.Push(0)
	minStack.Push(-3)

	// Test getMin
	if min := minStack.GetMin(); min != -3 {
		t.Errorf("GetMin() = %d, expected %d", min, -3)
	}

	// Test pop
	minStack.Pop()

	// Test top
	if top := minStack.Top(); top != 0 {
		t.Errorf("Top() = %d, expected %d", top, 0)
	}

	// Test getMin after pop
	if min := minStack.GetMin(); min != -2 {
		t.Errorf("GetMin() = %d, expected %d", min, -2)
	}

	// Test additional operations
	minStack.Push(-1)
	if min := minStack.GetMin(); min != -2 {
		t.Errorf("GetMin() = %d, expected %d", min, -2)
	}

	if top := minStack.Top(); top != -1 {
		t.Errorf("Top() = %d, expected %d", top, -1)
	}
}

func TestMinStackVerbose(t *testing.T) {
	// Test the MinStackVerbose implementation
	minStack := ConstructorVerbose()

	// Test push operations
	minStack.PushVerbose(5)
	minStack.PushVerbose(2)
	minStack.PushVerbose(8)
	minStack.PushVerbose(1)

	// Test getMin
	if min := minStack.GetMinVerbose(); min != 1 {
		t.Errorf("GetMin() = %d, expected %d", min, 1)
	}

	// Test pop
	minStack.PopVerbose()

	// Test top
	if top := minStack.TopVerbose(); top != 8 {
		t.Errorf("Top() = %d, expected %d", top, 8)
	}

	// Test getMin after pop
	if min := minStack.GetMinVerbose(); min != 2 {
		t.Errorf("GetMin() = %d, expected %d", min, 2)
	}
}
