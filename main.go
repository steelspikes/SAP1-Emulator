package main

import (
	"fmt"
	"os"
	"time"
)

type SAP struct {
	PC      uint8    // Max 4 bits
	RAM     [16]byte // 16 cells
	A       uint8
	Running bool
	O       uint8
}

type Computer interface {
	GetPC() uint8
	LoadState()
	NextPCStep()
	DecodeInstruction()
	GetA() uint8
	IsRunning() bool
}

func GetComputer() Computer {
	return &SAP{
		Running: true,
	}
}

func (sap *SAP) LoadState() {
	state, err := os.ReadFile("status.bin")
	if err != nil {
		fmt.Println("Error reading the file:", err)
		return
	}

	copy(sap.RAM[:], state)
}

func (sap *SAP) GetPC() uint8 {
	return sap.PC
}

func (sap *SAP) NextPCStep() {
	if sap.PC == 15 {
		sap.PC = 0
		return
	}
	sap.PC++
}

func (sap *SAP) GetA() uint8 {
	return sap.A
}

func (sap *SAP) IsRunning() bool {
	return sap.Running
}

func (sap *SAP) DecodeInstruction() {
	opcode := (sap.RAM[sap.PC] & 0b11110000) >> 4 // 1111 0000, move higher 4 buts to lower bits
	address := sap.RAM[sap.PC] & 0b00001111

	switch opcode {
	case 0b1011:
		{
			sap.A = sap.RAM[address]
		}
	case 0b0101:
		{
			sap.A += sap.RAM[address]
		}
	case 0b0111:
		{
			sap.A -= sap.RAM[address]
		}
	case 0b0000:
		{
			sap.O = sap.A
			fmt.Print("\033[H\033[2J\033[3J")
			fmt.Print(sap.O)
		}
	case 0b0100:
		{
			sap.Running = false
		}
	default:
		{
			// println("Unknown opcode")
		}
	}
}

func main() {
	ParseAssembler()

	var sap Computer = GetComputer()
	sap.LoadState()

	for sap.IsRunning() {
		sap.DecodeInstruction()
		time.Sleep(500 * time.Millisecond)
		sap.NextPCStep()
	}
}
