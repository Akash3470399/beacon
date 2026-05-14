package htypes

import (
	"fmt"
	"haffman/pkg/types/coretypes"
)

// Internal type's methods are defined here

// FreqTable
func (ft *FreqTable) Increment(b byte) {
	// Increment frequency of b byte in ft FreqTable

	ft[b]++
}

// CharNode

func (self *CharNode) Compare(o coretypes.Element) coretypes.CMP {
	if in, ok := o.(*InteranlNode); ok {
		if self.freq < in.freq {
			return coretypes.SMALLER
		} else if self.freq > in.freq {
			return coretypes.GREATER
		} else {
			return coretypes.EQUAL
		}
	} else if cn, ok := o.(*CharNode); ok {

		if self.freq < cn.freq {
			return coretypes.SMALLER
		} else if self.freq > cn.freq {
			return coretypes.GREATER
		} else {
			return coretypes.EQUAL
		}
	}
	return coretypes.CANT_COMPARE
}

func (cn *CharNode) Frequency() uint32 {
	return cn.freq
}
func (cn *CharNode) GetSymbol() byte {
	return cn.symbol
}

// InteranlNode

func (self *InteranlNode) Compare(o coretypes.Element) coretypes.CMP {
	return self.Left.Compare(self.Right)
}

func (in *InteranlNode) Frequency() uint32 {
	return in.freq
}

// Encoding Table
func (et EncodingTable) PrintEncodingTable() {
	fmt.Println("Encoding Table:")
	for symbol, code := range et {
		fmt.Printf("%c(%3v) -> %v\n", symbol, symbol, code)
	}
}
