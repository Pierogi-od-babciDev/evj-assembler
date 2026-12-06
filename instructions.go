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

func assembleInstruction(instr string, argsStr string, currentAddr int, labels map[string]int) ([]uint32, error) {
	switch instr {
	case "nop":
		return []uint32{0x00000013}, nil
	case "wfi":
		return []uint32{0x10500073}, nil
	case "ecall":
		return []uint32{0x00000073}, nil
	case "ebreak":
		return []uint32{0x00100073}, nil

	case "addi":
		args := strings.Split(argsStr, ",")
		if len(args) != 3 {
			return nil, fmt.Errorf("'addi' requires 3 arguments (e.g. addi t0, zero, 10)")
		}
		rd, err := parseRegister(args[0])
		if err != nil {
			return nil, err
		}
		rs1, err := parseRegister(args[1])
		if err != nil {
			return nil, err
		}
		imm, err := parseImmediate(args[2])
		if err != nil {
			return nil, err
		}
		return []uint32{encodeAddi(rd, rs1, imm)}, nil

	case "j":
		targetName := strings.ToLower(strings.TrimSpace(argsStr))
		targetAddr, exists := labels[targetName]
		if !exists {
			return nil, fmt.Errorf("unknown label '%s'", targetName)
		}
		offset := int32(targetAddr - currentAddr)
		return []uint32{encodeJump(offset)}, nil

	case "beq", "bne", "blt", "bge":
		args := strings.Split(argsStr, ",")
		if len(args) != 3 {
			return nil, fmt.Errorf("'%s' requires 3 arguments (e.g. %s t0, t1, label)", instr, instr)
		}
		rs1, err := parseRegister(args[0])
		if err != nil {
			return nil, err
		}
		rs2, err := parseRegister(args[1])
		if err != nil {
			return nil, err
		}
		targetName := strings.ToLower(strings.TrimSpace(args[2]))
		targetAddr, exists := labels[targetName]
		if !exists {
			return nil, fmt.Errorf("unknown label '%s'", targetName)
		}
		offset := int32(targetAddr - currentAddr)

		var funct3 uint32 = 0x0
		switch instr {
		case "beq":
			funct3 = 0x0
		case "bne":
			funct3 = 0x1
		case "blt":
			funct3 = 0x4
		case "bge":
			funct3 = 0x5
		}
		return []uint32{encodeBranch(funct3, rs1, rs2, offset)}, nil

	case "lui":
		args := strings.Split(argsStr, ",")
		if len(args) != 2 {
			return nil, fmt.Errorf("'lui' requires 2 arguments (e.g. lui t0, 0x10000)")
		}
		rd, err := parseRegister(args[0])
		if err != nil {
			return nil, err
		}
		imm, err := strconv.ParseUint(strings.TrimSpace(args[1]), 0, 32)
		if err != nil {
			return nil, fmt.Errorf("invalid number '%s'", args[1])
		}
		return []uint32{encodeLui(rd, uint32(imm))}, nil

	case "la":
		// Pseudo-instruction: la t2, tekst (loads the exact address of the label into the register)
		args := strings.Split(argsStr, ",")
		if len(args) != 2 {
			return nil, fmt.Errorf("[STATUS: ERROR] 'la' requires 2 arguments (e.g. la t2, label")
		}
		rd, err := parseRegister(args[0])
		if err != nil {
			return nil, err
		}
		targetName := strings.ToLower(strings.TrimSpace(args[1]))
		targetAddr, exists := labels[targetName]
		if !exists {
			return nil, fmt.Errorf("[STATUS: ERROR] Unknow label '%s'", targetName)
		}
		offset := int32(targetAddr - currentAddr)
		// We split the distance into the upper 20 bits (for `auipc`) and the lower 12 bits (for `addi`)
		hi := uint32((offset + 0x800) >> 12)
		lo := offset - int32(hi<<12)
		return []uint32{
			encodeAuipc(rd, hi),
			encodeAddi(rd, rd, lo),
		}, nil

	case "sb", "lbu", "sw", "lw":
		args := strings.Split(argsStr, ",")
		if len(args) != 2 {
			return nil, fmt.Errorf("[STATUS: ERROR] '%s' requires 2 arguments (e.g. %s t1, 0(t0))", instr, instr)
		}
		regFirst, err := parseRegister(args[0])
		if err != nil {
			return nil, err
		}
		memPart := strings.TrimSpace(args[1])
		openIdx := strings.Index(memPart, "(")
		closeIdx := strings.Index(memPart, ")")
		if openIdx == -1 || closeIdx == -1 || closeIdx < openIdx {
			return nil, fmt.Errorf("[STATUS: ERROR] Invalid memory syntax '%s' (expected offset(reg))", memPart)
		}
		offset, err := strconv.ParseInt(strings.TrimSpace(memPart[:openIdx]), 0, 16)
		if err != nil {
			return nil, fmt.Errorf("[STATUS: ERROR] Invalid offset")
		}
		rs1, err := parseRegister(memPart[openIdx+1 : closeIdx])
		if err != nil {
			return nil, err
		}

		switch instr {
		case "sb":
			return []uint32{encodeSb(rs1, regFirst, int32(offset))}, nil
		case "lbu":
			return []uint32{encodeLbu(regFirst, rs1, int32(offset))}, nil
		case "sw":
			return []uint32{encodeSw(rs1, regFirst, int32(offset))}, nil
		case "lw":
			return []uint32{encodeLw(regFirst, rs1, int32(offset))}, nil
		}
		return nil, nil

	case "call":
		targetName := strings.ToLower(strings.TrimSpace(argsStr))
		targetAddr, exists := labels[targetName]
		if !exists {
			return nil, fmt.Errorf("[STATUS: ERROR] Unknow function label '%s'", targetName)
		}
		offset := int32(targetAddr - currentAddr)
		return []uint32{encodeJal(1, offset)}, nil

	case "ret":
		return []uint32{0x00008067}, nil

	case "add", "sub", "xor", "or", "and":
		args := strings.Split(argsStr, ",")
		if len(args) != 3 {
			return nil, fmt.Errorf("[STATUS: ERROR] '%s' requires 3 registers (e.g. %s t0, t1, t2", instr, instr)
		}
		rd, err := parseRegister(args[0])
		if err != nil {
			return nil, err
		}
		rs1, err := parseRegister(args[1])
		if err != nil {
			return nil, err
		}
		rs2, err := parseRegister(args[2])
		if err != nil {
			return nil, err
		}

		var funct3, funct7 uint32
		switch instr {
		case "add":
			funct3, funct7 = 0x0, 0x00
		case "sub":
			funct3, funct7 = 0x0, 0x20
		case "xor":
			funct3, funct7 = 0x4, 0x00
		case "or":
			funct3, funct7 = 0x6, 0x00
		case "and":
			funct3, funct7 = 0x7, 0x00
		}
		return []uint32{encodeRType(funct7, funct3, rd, rs1, rs2)}, nil

	default:
		return nil, fmt.Errorf("[STATUS: ERROR] Unknown RISC-V instruction '%s'", instr)
	}
}
