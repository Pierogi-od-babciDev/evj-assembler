// ============================
//	           EVJ
//	AUTHOR: PierogiDev
//	LICENSE: MIT License
//  VERSION: 1.0.0
// ============================

package main

import (
	"fmt"
	"os"
)

func parseArgs() (string, string, error) {
	if len(os.Args) < 2 {
		return "", "", fmt.Errorf("[STATUS: ERROR] No input file provided (usage: evj <input file> -o <output file>)")
	}

	inputFile := os.Args[1]
	outputFile := "output.bin" // Defoult name if user dont provide name

	for i := 2; i < len(os.Args); i++ {
		if os.Args[i] == "-o" {
			if i+1 >= len(os.Args) {
				return "", "", fmt.Errorf("[STATUS: ERROR] Missing file name after '-o'")
			}
			outputFile = os.Args[i+1]
			i++
		} else {
			return "", "", fmt.Errorf("[STATUS: ERROR] Unknow flag '%s'", os.Args[i])
		}
	}
	return inputFile, outputFile, nil
}
