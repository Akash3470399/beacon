package cbtree

import (
	"fmt"
	"haffman/pkg/types/coretypes"
)

// CompBinaryTree methods
// Private Methods

func (cbt *CompBinaryTree) getNodeAt(index int) *Node {
	if cbt.isValidIndex(index) {
		return cbt.data[index]
	}
	return nil
}

func (cbt *CompBinaryTree) isValidIndex(index int) bool {
	return (index > -1) && (index < len(cbt.data))
}

func (cbt *CompBinaryTree) isValidNode(node *Node) bool {
	nodeIndex := node.index
	nodeData := node.data
	if !cbt.isValidIndex(nodeIndex) {
		return false
	}
	treeNodeIndex := cbt.data[nodeIndex].index
	treeNodeData := cbt.data[nodeIndex].data
	return (treeNodeIndex == nodeIndex) && (nodeData.Compare(treeNodeData) == coretypes.EQUAL)
}

// Public Methods

func (cbt *CompBinaryTree) GetLeftChild(parentNode *Node) *Node {
	if cbt.IsEmpty() || (!cbt.isValidNode(parentNode)) {
		return nil
	}

	parentIndex := parentNode.index
	var leftChildIndex = (parentIndex * 2) + 1
	return cbt.getNodeAt(leftChildIndex)
}
func (cbt *CompBinaryTree) GetParent(childNode *Node) *Node {
	if cbt.isValidNode(childNode) {
		var childIndex int = childNode.index
		if childIndex <= 0 || childIndex >= len(cbt.data) {
			return nil
		}
		parentIndex := (childIndex - 1) / 2
		return cbt.getNodeAt(parentIndex)
	}
	return nil
}

func (cbt *CompBinaryTree) GetRightChild(parentNode *Node) *Node {
	if cbt.IsEmpty() || (!cbt.isValidNode(parentNode)) {
		return nil
	}

	parentIndex := parentNode.index
	var rightChildIndex = (parentIndex * 2) + 2
	return cbt.getNodeAt(rightChildIndex)
}

func (cbt *CompBinaryTree) GetRoot() *Node {
	if cbt.IsEmpty() {
		return nil
	}

	return cbt.getNodeAt(0)
}

func (cbt *CompBinaryTree) GetLastLeaf() *Node {
	if cbt.IsEmpty() {
		return nil
	}
	lastLeafIndex := len(cbt.data) - 1
	return cbt.getNodeAt(lastLeafIndex)
}

func (cbt *CompBinaryTree) Insert(e coretypes.Element) {
	index := cbt.NodesCount()
	if cbt.IsEmpty() {
		index = 0
	}
	node := NewNode(index, e)
	cbt.data = append(cbt.data, node)
}

func (cbt *CompBinaryTree) IsEmpty() bool {
	return (len(cbt.data) == 0)
}

func (cbt *CompBinaryTree) NodesCount() int {
	return len(cbt.data)
}

func (cbt *CompBinaryTree) PopRoot() *Node {
	if cbt.IsEmpty() {
		return nil
	}

	root := cbt.data[0]
	last := cbt.data[len(cbt.data)-1]

	// TODO capacity of cbt.data can be shrinked wrt its size for better memory use
	cbt.data = cbt.data[:len(cbt.data)-1]
	if len(cbt.data) > 0 {
		last.index = 0
		cbt.data[0] = last
	}

	return root
}

func (cbt *CompBinaryTree) PrintTree() {
	// NOTE Taken from GPT, does the work
	var printNode func(index int, prefix string, isLeft bool)
	printNode = func(index int, prefix string, isLeft bool) {
		if index >= len(cbt.data) {
			return
		}

		fmt.Print(prefix)
		if index == 0 {
			fmt.Println(cbt.data[index])
		} else if isLeft {
			fmt.Printf("└── %v\n", cbt.data[index])
		} else {
			fmt.Printf("├── %v\n", cbt.data[index])
		}

		newPrefix := prefix
		if index != 0 {
			if isLeft {
				newPrefix += "    "
			} else {
				newPrefix += "│   "
			}
		}

		// Recurse on children
		printNode(2*index+2, newPrefix, false)
		printNode(2*index+1, newPrefix, true)
	}

	printNode(0, "", false)
	println()
}

func (cbt *CompBinaryTree) SwapNodes(node1, node2 *Node) {
	if cbt.isValidNode(node1) && cbt.isValidNode(node2) {
		// A hack we can just swap internal node data, insted of swapping whole node in tree
		node1.data, node2.data = node2.data, node1.data
	}
}

func (cbt *CompBinaryTree) SwapWithLeftChild(node *Node) {
	if cbt.isValidNode(node) {
		leftChildNode := cbt.GetLeftChild(node)
		if leftChildNode != nil {
			cbt.SwapNodes(leftChildNode, node)
		}
	}
}

func (cbt *CompBinaryTree) SwapWithParent(node *Node) {
	if cbt.isValidNode(node) {
		parentNode := cbt.GetParent(node)
		if parentNode != nil {
			cbt.SwapNodes(parentNode, node)

		}
	}
}

func (cbt *CompBinaryTree) SwapWithRightChild(node *Node) {
	if cbt.isValidNode(node) {
		rightChildNode := cbt.GetRightChild(node)
		if rightChildNode != nil {
			cbt.SwapNodes(rightChildNode, node)
		}
	}
}

// Node Methods
func (node *Node) GetData() coretypes.Element {
	return node.data
}

func (node *Node) String() string {
	return fmt.Sprintf("Node(index=%v, data=%v)", node.index, node.data)
}

func (self *Node) Compare(o coretypes.Element) coretypes.CMP {
	other := o.(*Node)
	return self.GetData().Compare(other.GetData())
}
