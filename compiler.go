// ============================
//             EVJ
//  AUTHOR: PierogiDev
//  LICENSE: MIT License
//  VERSION: 1.1.0
// ============================

package main

import (
	"encoding/binary"
	"fmt"
	"strconv"
	"strings"
)

// Helping function, change 32-bits word to 4-bites
func emit32(code []byte, instruction uint32) []byte {
	var buf [4]byte
	binary.LittleEndian.PutUint32(buf[:], instruction)
	return append(code, buf[:]...)
}

func compile(source string) ([]byte, error) {
	lines := strings.Split(source, "\n")

	// ===================================
	// STEP 1: Collecting label addresses
	// ===================================
	labels := make(map[string]int)
	currentAddr := 0

	for lineNumber, line := range lines {
		if idx := strings.Index(line, "#"); idx != -1 {
			line = line[:idx]
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// We check whether the line is a label (it ends with ':')
		if strings.HasSuffix(line, ":") {
			labelName := strings.ToLower(strings.TrimSuffix(line, ":"))
			if _, exists := labels[labelName]; exists {
				return nil, fmt.Errorf("[STATUS: ERROR] Line %d: Duplicate label '%s'", lineNumber+1, labelName)
			}
			labels[labelName] = currentAddr
			continue
		}

		if strings.HasPrefix(strings.ToLower(line), ".string ") {
			textPart := strings.TrimSpace(line[8:])
			if !strings.HasPrefix(textPart, "\"") || !strings.HasSuffix(textPart, "\"") || len(textPart) < 2 {
				return nil, fmt.Errorf("[STATUS: ERROR] Line %d: invalid .string syntax", lineNumber+1)
			}
			strContent := strings.ReplaceAll(textPart[1:len(textPart)-1], "\\n", "\n")
			currentAddr += len(strContent) + 1
			continue
		}

		if strings.HasPrefix(strings.ToLower(line), ".byte ") {
			byteItems := strings.Split(line[6:], ",")
			currentAddr += len(byteItems)
			continue
		}

		if strings.HasPrefix(strings.ToLower(line), ".zero ") {
			count, err := strconv.Atoi(strings.TrimSpace(line[6:]))
			if err != nil || count < 0 {
				return nil, fmt.Errorf("[STATUS: ERROR] Line %d: invalid .zero count", lineNumber+1)
			}
			currentAddr += count
			continue
		}

		firstWord := strings.ToLower(strings.Fields(line)[0])
		if firstWord == "la" {
			currentAddr += 8
		} else {
			currentAddr += 4
		}
	}

	// =======================================
	// STEP 2: Generating bytes (machine code)
	// =======================================
	var machineCode []byte
	currentAddr = 0

	for lineNumber, line := range lines {
		if idx := strings.Index(line, "#"); idx != -1 {
			line = line[:idx]
		}

		line = strings.TrimSpace(line)
		if line == "" || strings.HasSuffix(line, ":") {
			continue
		}

		line = strings.ReplaceAll(line, "\t", " ")
		parts := strings.SplitN(line, " ", 2)
		instr := strings.ToLower(strings.TrimSpace(parts[0]))
		argsStr := ""
		if len(parts) > 1 {
			argsStr = parts[1]
		}

		if strings.HasPrefix(strings.ToLower(line), ".string ") {
			textPart := strings.TrimSpace(line[8:])
			strContent := strings.ReplaceAll(textPart[1:len(textPart)-1], "\\n", "\n")
			machineCode = append(machineCode, []byte(strContent)...)
			machineCode = append(machineCode, 0x00)
			currentAddr += len(strContent) + 1
			continue
		}

		if strings.HasPrefix(strings.ToLower(line), ".byte ") {
			byteItems := strings.Split(line[6:], ",")
			for _, item := range byteItems {
				val, err := strconv.ParseInt(strings.TrimSpace(item), 0, 16)
				if err != nil || val < -128 || val > 255 {
					return nil, fmt.Errorf("[STATUS: ERROR] Line %d: invalid byte value '%s'", lineNumber+1, strings.TrimSpace(item))
				}
				machineCode = append(machineCode, byte(val))
				currentAddr++
			}
			continue
		}

		if strings.HasPrefix(strings.ToLower(line), ".zero ") {
			count, _ := strconv.Atoi(strings.TrimSpace(line[6:]))
			for i := 0; i < count; i++ {
				machineCode = append(machineCode, 0x00)
			}
			currentAddr += count
			continue
		}

		codes, err := assembleInstruction(instr, argsStr, currentAddr, labels)
		if err != nil {
			return nil, fmt.Errorf("[STATUS: ERROR] Line %d: %v", lineNumber+1, err)
		}

		for _, c := range codes {
			machineCode = emit32(machineCode, c)
			currentAddr += 4
		}
	}
	return machineCode, nil
}
