// ============================
//             EVJ
//  AUTHOR: PierogiDev
//  LICENSE: MIT License
//  VERSION: 1.0.0
// ============================

package main

import (
	"fmt"
	"strconv"
	"strings"
)

func encodeAddi(rd, rs1 uint32, imm int32) uint32 {
	return 0x00000013 | (rd << 7) | (rs1 << 15) | (uint32(imm&0xFFF) << 20)
}

func encodeJump(offset int32) uint32 {
	return encodeJal(0, offset)
}

func encodeLui(rd uint32, imm uint32) uint32 {
	// 0x00000037 is the opcode for the LUI instruction
	return 0x00000037 | (rd << 7) | ((imm & 0xFFFFF) << 12)
}

func encodeSb(rs1, rs2 uint32, offset int32) uint32 {
	imm4_0 := uint32(offset) & 0x1F
	imm11_5 := (uint32(offset) >> 5) & 0x7F
	// 0x00000023 is the SB (Store Byte) command code
	return 0x00000023 | (imm4_0 << 7) | (rs1 << 15) | (rs2 << 20) | (imm11_5 << 25)
}

func parseImmediate(val string) (int32, error) {
	val = strings.TrimSpace(val)

	// 1. We check whether the user has entered a character within apostrophes, e.g., 'E'
	if strings.HasPrefix(val, "'") && strings.HasSuffix(val, "'") && len(val) >= 3 {
		charPart := val[1 : len(val)-1] // we remove apostrophes from the middle

		// Handling the special newline character '\n'
		if charPart == "\\n" {
			return 10, nil
		}
		if len(charPart) == 1 {
			return int32(charPart[0]), nil // returns the ASCII code of a character
		}
		return 0, fmt.Errorf("[STATUS: ERROR] Invalid character literal '%s'", val)
	}

	// 2. If there are no apostrophes, we treat it as an ordinary number (e.g., 69 or 0x45)
	num, err := strconv.ParseInt(val, 0, 16)
	if err != nil {
		return 0, fmt.Errorf("[STATUS: ERROR] Invalid number '%s'", val)
	}
	return int32(num), nil
}

func encodeBranch(funct3 uint32, rs1, rs2 uint32, offset int32) uint32 {
	u := uint32(offset)

	bit12 := (u >> 12) & 0x1
	bits10_5 := (u >> 5) & 0x3F
	bits4_1 := (u >> 1) & 0xF
	bit11 := (u >> 11) & 0x1

	imm := (bit12 << 31) | (bits10_5 << 25) | (bits4_1 << 8) | (bit11 << 7)
	// 0x00000063 is the opcode for conditional branch instructions in RISC-V
	return 0x00000063 | (funct3 << 12) | (rs1 << 15) | (rs2 << 20) | imm
}

func encodeAuipc(rd uint32, imm uint32) uint32 {
	// 0x00000017 is the opcode for the AUIPC instruction in RISC-V
	return 0x00000017 | (rd << 7) | ((imm & 0xFFFFF) << 12)
}

func encodeLbu(rd, rs1 uint32, offset int32) uint32 {
	// 0x00004003 is the LBU (Load Byte Unsigned) command code in RISC-V
	return 0x00004003 | (rd << 7) | (rs1 << 15) | (uint32(offset&0xFFF) << 20)
}

func encodeJal(rd uint32, offset int32) uint32 {
	u := uint32(offset)
	bit20 := (u >> 20) & 0x1
	bits10_1 := (u >> 1) & 0x3FF
	bit11 := (u >> 11) & 0x1
	bits19_12 := (u >> 12) & 0xFF

	imm := (bit20 << 31) | (bits10_1 << 21) | (bit11 << 20) | (bits19_12 << 12)
	return 0x0000006F | (rd << 7) | imm
}

func encodeRType(funct7, funct3, rd, rs1, rs2 uint32) uint32 {
	// 0x00000033 is a fixed opcode for R-type instructions in RISC-V
	return 0x00000033 | (rd << 7) | (funct3 << 12) | (rs1 << 15) | (rs2 << 20) | (funct7 << 25)
}

func encodeSw(rs1, rs2 uint32, offset int32) uint32 {
	imm4_0 := uint32(offset) & 0x1F
	imm11_5 := (uint32(offset) >> 5) & 0x7F
	// 0x00002023 is the opcode for the SW instruction (funct3 = 0x2) in RISC-V
	return 0x00002023 | (imm4_0 << 7) | (rs1 << 15) | (rs2 << 20) | (imm11_5 << 25)
}

func encodeLw(rd, rs1 uint32, offset int32) uint32 {
	// 0x00002003 is the LW command code (funct3 = 0x2) in RISC-V
	return 0x00002003 | (rd << 7) | (rs1 << 15) | (uint32(offset&0xFFF) << 20)
}
