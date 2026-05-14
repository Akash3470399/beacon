package htypes

import "haffman/pkg/types/coretypes"

// All internal types are defined here

type FreqTable [256]uint32

type HaffmanNode interface {
	coretypes.Element
	Frequency() uint32
}

type CharNode struct {
	symbol byte
	freq   uint32
}

type InteranlNode struct {
	Left  HaffmanNode
	Right HaffmanNode
	freq  uint32
}

type EncodingTable map[byte]string
