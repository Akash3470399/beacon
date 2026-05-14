package internal

import (
	"errors"
	"fmt"
)

var (
	ErrFreqTable = errors.New("Unable to build frequency table")
)

func HandleError(err error) {
	fmt.Println(err)
}
