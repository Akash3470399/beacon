package services

import (
	"fmt"
	"haffman/internal"
	"haffman/internal/config"
	"haffman/internal/types/htypes"
	"io"
	"os"
)

func CreateFreqTable(reader io.Reader) (*htypes.FreqTable, error) {
	var freqTab = htypes.NewFreqTable()
	var buf = make([]byte, config.FreqTabReadBufSize)

	for {
		nbytes, err := reader.Read(buf)
		if err != nil && err != io.EOF {
			internal.HandleError(err)
		}

		for i := range nbytes {
			freqTab.Increment(buf[i])
		}

		if err == io.EOF {
			break
		}
	}

	return freqTab, nil
}

func EncodeAndWriteText(reader io.Reader, encTable htypes.EncodingTable, writer io.Writer) {
	var encInBuf = make([]byte, config.EncInBufSize)
	var encText string = ""
	for {
		nbytes, err := reader.Read(encInBuf)
		if err != nil && err != io.EOF {
			internal.HandleError(err)
		}
		encTextLen := len(encText)

		if encTextLen+nbytes > config.EncTextFlushSize {
			wrBytes := flushEncodeingText(encText)
			_, err := writer.Write(wrBytes)
			internal.HandleError(err)

			rem := encTextLen % 8
			encText = encText[encTextLen-rem:]
		}

		if err == io.EOF {
			wrBytes := flushEncodeingText(encText)
			fmt.Println(encText)
			_, err := writer.Write(wrBytes)
			internal.HandleError(err)
			break
		}

		for i := range nbytes {
			encText += encTable[encInBuf[i]]
		}
	}
}

func flushEncodeingText(encText string) []byte {

	nbytes := len(encText) / 8
	encOutBuf := make([]byte, nbytes)
	for byteItr := range nbytes {
		encOutBuf[byteItr] = 0
		for bitItr := range 8 {
			encOutBuf[byteItr] <<= 1
			encOutBuf[byteItr] |= encText[byteItr*8+bitItr] - '0'
		}
	}

	return encOutBuf
}

func CreateFreqTableForFile(filename string) *htypes.FreqTable {
	file, err := os.Open(filename)
	internal.HandleError(err)
	freqTable, err := CreateFreqTable(file)
	internal.HandleError(err)
	defer file.Close()
	return freqTable
}

func EncodeFileWithEncoding(filename string, encTable htypes.EncodingTable) {
	inputFile, err := os.Open(filename)
	internal.HandleError(err)
	outputFile, err := os.Create(filename + ".henc")
	internal.HandleError(err)

	EncodeAndWriteText(inputFile, encTable, outputFile)

	// incomplete
}
