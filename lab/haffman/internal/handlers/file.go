package handlers

import (
	"haffman/internal/services"
)

func EncodeFile(filename string) {
	ft := services.CreateFreqTableForFile(filename)
	// Build Tree & create encoding table by traversing it
	encodingTable := services.CreateEncodingTable(ft)
	encodingTable.PrintEncodingTable()
	services.EncodeFileWithEncoding(filename, encodingTable)
	// Encode the file content and save file
	
	// services.EncodeFileWithEncoding(filename, encodingTable)
}

func DecodeFile(filename string) {

}
