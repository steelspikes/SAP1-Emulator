package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type RAMState struct {
	state [16]byte
}

func (rs *RAMState) readAssemblyFile() {
	code, err := os.ReadFile("code.asm")
	if err != nil {
		fmt.Println("Error reading the file:", err)
		return
	}

	codeText := strings.Split(string(code), "\n")
	readingDeclares := false
	declaredSymbols := make(map[string]uint8, 16)
	nextRAMCell := 0

	for _, v := range codeText {
		v = strings.TrimSpace(v)

		if len(v) == 0 {
			continue
		}

		if v == "WITH:" {
			readingDeclares = true
			continue
		}

		if v == "DO:" {
			readingDeclares = false
			continue
		}

		splitted := strings.Split(v, " ")
		sName, sValue := splitted[0], ""

		if len(splitted) > 1 {
			sValue = splitted[1]
		}

		if readingDeclares {
			uValue, err := strconv.Atoi(sValue)
			if err != nil {
				fmt.Println("Invalid value", err)
			}
			rs.state[nextRAMCell] = byte(uValue)

			declaredSymbols[sName] = uint8(nextRAMCell)
		} else {
			var address byte
			if len(sValue) > 0 {
				symbol, ok := declaredSymbols[sValue]

				if !ok {
					fmt.Println("Identifier not exists", sValue)
					break
				}

				address = byte(symbol)
			}
			var opcode byte
			switch sName {
			case "LDA":
				{
					opcode = byte(0b10110000) // Put opcode
				}
			case "ADD":
				{
					opcode = byte(0b01010000) // Put opcode

				}
			case "SUB":
				{
					opcode = byte(0b01110000) // Put opcode

				}
			case "OUT":
				{
					opcode = byte(0b00000000) // Put opcode
					address = 0

				}
			case "HLT":
				{
					opcode = byte(0b01000000) // Put opcode
					address = 0

				}
			}

			instruction := opcode | address
			rs.state[nextRAMCell] = instruction
		}

		nextRAMCell++
	}
}

func (rs *RAMState) saveAssembledFile() {
	err := os.WriteFile("status.bin", rs.state[:], 0644)
	if err != nil {
		fmt.Println("Error writing the file", err)
		return
	}
}

func ParseAssembler() {
	rs := RAMState{}
	rs.readAssemblyFile()
	rs.saveAssembledFile()
}
