package services

import (
	"haffman/internal/types/htypes"
	"haffman/pkg/types/minheap"
)

func traverseNode(node htypes.HaffmanNode, nextPath string, et htypes.EncodingTable) {
	if cn, ok := node.(*htypes.CharNode); ok {
		et[cn.GetSymbol()] = nextPath
	} else if in, ok := node.(*htypes.InteranlNode); ok {
		traverseNode(in.Left, nextPath+"0", et)
		traverseNode(in.Right, nextPath+"1", et)
	}
}

func CreateEncodingTable(freqTable *htypes.FreqTable) htypes.EncodingTable {
	encTable := htypes.NewEncodingTable()
	minHeap := minheap.NewMinHeap()
	for charByte, freq := range freqTable {
		if freq > 0 {
			charNode := htypes.NewCharNode(byte(charByte), freq)
			minHeap.Insert(charNode)
		}
	}
	minHeap.PrintHeap()

	for minHeap.Size() > 1 {
		node1 := minHeap.PopMin().(htypes.HaffmanNode)
		node2 := minHeap.PopMin().(htypes.HaffmanNode)
		internalNode := htypes.NewInteranlNode(node1, node2)
		minHeap.Insert(internalNode)

		// fmt.Println("running")
	}

	rootNode := minHeap.PopMin().(htypes.HaffmanNode)
	traverseNode(rootNode, "", encTable)

	return encTable
}
