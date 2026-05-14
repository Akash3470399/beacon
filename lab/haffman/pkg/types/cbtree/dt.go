package cbtree

import "haffman/pkg/types/coretypes"

type Node struct {
	index int
	data  coretypes.Element
}

type CompBinaryTree struct {
	data []*Node
}
