package minheap

import (
	"haffman/pkg/types/coretypes"
)

// MinHeap methods
// Private Methods

func (mh *MinHeap) heapifyUp() {
	leaf := mh.tree.GetLastLeaf()
	parent := mh.tree.GetParent(leaf)

	for parent != nil {
		if leaf.Compare(parent) == coretypes.SMALLER {
			mh.tree.SwapNodes(leaf, parent)
			parent = mh.tree.GetParent(parent) // as Now parent is new leaf/sub-tree to check
		} else {
			break
		}
	}
}

func (mh *MinHeap) heapifyDown() {
	root := mh.tree.GetRoot()
	for {
		left := mh.tree.GetLeftChild(root)
		right := mh.tree.GetRightChild(root)

		if left == nil && right == nil {
			break
		}

		smallestChild := left
		if right != nil && right.Compare(left) == coretypes.SMALLER {
			smallestChild = right
		}

		if smallestChild.Compare(root) == coretypes.SMALLER {
			mh.tree.SwapNodes(smallestChild, root)
			root = smallestChild
		} else {
			break
		}
	}

}

// Public Methods

func (mh *MinHeap) PrintHeap() {
	mh.tree.PrintTree()
}

func (mh *MinHeap) GetMin() coretypes.Element {
	if mh.tree.IsEmpty() {
		return nil
	}

	return mh.tree.GetRoot().GetData()
}

func (mh *MinHeap) Insert(e coretypes.Element) {
	mh.tree.Insert(e)
	mh.heapifyUp()
}

func (mh *MinHeap) Size() int {
	return mh.tree.NodesCount()
}

func (mh *MinHeap) PopMin() coretypes.Element {
	if mh.tree.IsEmpty() {
		return nil
	}

	node := mh.tree.PopRoot()
	mh.heapifyDown()
	return node.GetData()
}
