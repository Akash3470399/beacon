package htypes

// factory methods for internal types

func NewFreqTable() *FreqTable {
	return &FreqTable{0}
}

func NewCharNode(symbol byte, freq uint32) *CharNode {
	return &CharNode{symbol: symbol, freq: freq}
}

func NewInteranlNode(left, right HaffmanNode) *InteranlNode {
	return &InteranlNode{
		Left:  left,
		Right: right,
		freq:  left.Frequency() + right.Frequency(),
	}
}

func NewEncodingTable() EncodingTable {
	return make(EncodingTable)
}
