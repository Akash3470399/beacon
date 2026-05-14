package main

import (

	// "haffman/pkg/types/cbtree"
	"fmt"
	"haffman/internal/handlers"
	"haffman/internal/types/htypes"
	"haffman/pkg/types/coretypes"
)

type MyInt int

func (self MyInt) Compare(o coretypes.Element) coretypes.CMP {
	other := o.(MyInt)
	if self < other {
		return coretypes.SMALLER
	} else if self > other {
		return coretypes.GREATER
	} else {
		return coretypes.EQUAL
	}
}

func PrintNode(node htypes.HaffmanNode) {
	if cn, ok := node.(*htypes.CharNode); ok {
		fmt.Println("char", cn)
	} else if cn, ok := node.(*htypes.InteranlNode); ok {
		fmt.Println("inter", cn)
		PrintNode(cn.Left)
		PrintNode(cn.Right)

	}
}

func main() {
	handlers.EncodeFile("demo.txt")

	// ft := htypes.NewFreqTable()
	// ft.Increment('a')
	// ft.Increment('a')
	// ft.Increment('a')
	// ft.Increment('b')
	// ft.Increment('b')
	// ft.Increment('d')
	// ft.Increment('d')
	// ft.Increment('c')
	// ft.Increment('e')
	// ft.Increment('f')

	// et := services.CreateEncodingTable(ft)
	// et.PrintEncodingTable()

}
