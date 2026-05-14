package minheap

import "haffman/pkg/types/cbtree"

func NewMinHeap() *MinHeap {
	return &MinHeap{tree: cbtree.NewCompBinaryTree()}
}
