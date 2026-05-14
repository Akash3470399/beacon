package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"log"
)

// -----------------------------
// Custom Data Structure
// -----------------------------
type TempUser struct {
	ID       int32
	Score    float64
	Active   bool
	Nickname string
}

// -----------------------------
// Marshal Function
// Layout:
// | id (4 bytes) |
// | score (8 bytes) |
// | active (1 byte) |
// | nickname_length (4 bytes) |
// | nickname bytes |
// -----------------------------
func MarshalTempUser(u TempUser) ([]byte, error) {
	buf := new(bytes.Buffer)

	// ID (int32)
	if err := binary.Write(buf, binary.BigEndian, u.ID); err != nil {
		return nil, err
	}

	// Score (float64)
	if err := binary.Write(buf, binary.BigEndian, u.Score); err != nil {
		return nil, err
	}

	// Active (1 byte)
	var activeByte byte = 0
	if u.Active {
		activeByte = 1
	}
	if err := buf.WriteByte(activeByte); err != nil {
		return nil, err
	}

	// Nickname
	nicknameBytes := []byte(u.Nickname)
	length := int32(len(nicknameBytes))

	// Write nickname length
	if err := binary.Write(buf, binary.BigEndian, length); err != nil {
		return nil, err
	}

	// Write nickname bytes
	if _, err := buf.Write(nicknameBytes); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

// -----------------------------
// Unmarshal Function
// -----------------------------
func UnmarshalTempUser(data []byte) (*TempUser, error) {
	buf := bytes.NewReader(data)

	var u TempUser

	// Read ID
	if err := binary.Read(buf, binary.BigEndian, &u.ID); err != nil {
		return nil, err
	}

	// Read Score
	if err := binary.Read(buf, binary.BigEndian, &u.Score); err != nil {
		return nil, err
	}

	// Read Active
	activeByte, err := buf.ReadByte()
	if err != nil {
		return nil, err
	}
	u.Active = activeByte == 1

	// Read Nickname Length
	var length int32
	if err := binary.Read(buf, binary.BigEndian, &length); err != nil {
		return nil, err
	}

	// Read Nickname Bytes
	nicknameBytes := make([]byte, length)
	if _, err := buf.Read(nicknameBytes); err != nil {
		return nil, err
	}

	u.Nickname = string(nicknameBytes)

	return &u, nil
}

// -----------------------------
// Main Function (Demo)
// -----------------------------
func main() {
	original := TempUser{
		ID:       101,
		Score:    99.75,
		Active:   true,
		Nickname: "marshal_master",
	}

	fmt.Println("Original Struct:")
	fmt.Printf("%+v\n\n", original)

	// Marshal
	data, err := MarshalTempUser(original)
	if err != nil {
		log.Fatal("Marshal error:", err)
	}

	fmt.Println("Binary Data:")
	fmt.Println(data)
	fmt.Println()

	// Unmarshal
	decoded, err := UnmarshalTempUser(data)
	if err != nil {
		log.Fatal("Unmarshal error:", err)
	}

	fmt.Println("Decoded Struct:")
	fmt.Printf("%+v\n", *decoded)
}