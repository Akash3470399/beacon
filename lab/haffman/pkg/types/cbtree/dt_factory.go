package cbtree

import "haffman/pkg/types/coretypes"

func NewCompBinaryTree() *CompBinaryTree {
	return &CompBinaryTree{}
}

func NewNode(index int, data coretypes.Element) *Node {
	return &Node{index: index, data: data}
}
