package coretypes

type CMP int

const (
	SMALLER CMP = -1
	EQUAL   CMP = 0
	GREATER CMP = 1
	CANT_COMPARE CMP = 2
)

type Element interface {
	Compare(other Element) CMP
}
