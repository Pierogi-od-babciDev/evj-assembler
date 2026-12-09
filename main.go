// ============================
//             EVJ
//  AUTHOR: PierogiDev
//  LICENSE: MIT License
//  VERSION: 1.1.0
// ============================

package main

import (
	"fmt"
	"os"
)

func main() {
	inputFile, outputFile, err := parseArgs()
	if err != nil {
		fmt.Printf("[STATUS: ERROR] %v\n", err)
		return
	}

	data, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Printf("[STATUS: ERROR] Cannot read file '%s': %v\n", inputFile, err)
		return
	}

	machineCode, err := compile(string(data))
	if err != nil {
		fmt.Printf("[STATUS: ERROR] %v\n", err)
		return
	}

	err = os.WriteFile(outputFile, machineCode, 0644)
	if err != nil {
		fmt.Printf("[STATUS: ERROR] Cannot write file '%s': %v\n", outputFile, err)
		return
	}

	fmt.Printf("[STATUS: OK] Compiled '%s' -> '%s' (%d bytes)\n", inputFile, outputFile, len(machineCode))
}
