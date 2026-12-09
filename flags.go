// ============================
//	           EVJ
//	AUTHOR: PierogiDev
//	LICENSE: MIT License
//  VERSION: 1.1.0
// ============================

package main

import (
	"fmt"
	"os"
)

func parseArgs() (string, string, error) {
	if len(os.Args) < 2 {
		return "", "", fmt.Errorf("[STATUS: ERROR] No input file provided (usage (see command): 'evj --help'")
	}

	evjVersion := "1.1.0"
	inputFile := os.Args[1]
	outputFile := "output.bin" // Default name if user dont provide name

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

	// Version flag (--version / -v)
	for i := 1; i < len(os.Args); i++ {
		if os.Args[i] == "--version" || os.Args[i] == "-v" {
			if i+1 < len(os.Args) {
				return "", "", fmt.Errorf("[STATUS: WARN] --version / -v, don't need another string!")
			}
			fmt.Printf("EVJ Assembler %s\n", evjVersion)
			os.Exit(0)

		}
	}

	// Verify flag (--verify)
	for i := 1; i < len(os.Args); i++ {
		if os.Args[i] == "--verify" {
			if i+1 < len(os.Args) {
				return "", "", fmt.Errorf("[STATUS: WARN] --verify, don't need another string!")
			}
			verifyEVJ(evjVersion)
			os.Exit(0)
		}
	}

	// Install flag (--install)
	for i := 1; i < len(os.Args); i++ {
		if os.Args[i] == "--install" {
			if i+1 < len(os.Args) {
				return "", "", fmt.Errorf("[STATUS: WARN] --install, don't need another string!")
			}
			installEVJ()
			os.Exit(0)
		}
	}

	// Uninstall flag (--uninstall)
	for i := 1; i < len(os.Args); i++ {
		if os.Args[i] == "--uninstall" {
			if i+1 < len(os.Args) {
				return "", "", fmt.Errorf("[STATUS: WARN] --uninstall, don't need another string!")
			}
			uninstallEVJ()
			os.Exit(0)
		}
	}

	// Update flag (--update / -upd)
	for i := 1; i < len(os.Args); i++ {
		if os.Args[i] == "--update" || os.Args[i] == "-upd" {
			if i+1 < len(os.Args) {
				return "", "", fmt.Errorf("[STATUS: WARN] --update / -upd, don't need another string!")
			}
			checkForUpdates(evjVersion)
			os.Exit(0)
		}
	}

	// Help flag (--help \ -h)
	for i := 1; i < len(os.Args); i++ {
		if os.Args[i] == "--help" || os.Args[i] == "-h" {
			if i+1 < len(os.Args) {
				return "", "", fmt.Errorf("[STATUS: WARN} --help / -h, don't need another string!")
			}
			fmt.Printf(`EVJ Assembler v%s - A lightweight, two-pass RISC-V assembler written in Go
More at GitHub:
  https://github.com/Pierogi-od-babciDev/evj-assembler

Usage:
  evj <input_file> -o <output_file>
  evj [flag]

Flags:
  -o <file>       Specify the output flat binary file (.bin)
  -v, --version   Display current EVJ version
  -h, --help      Show this help message
  -upd, --update  Check for updates and install the latest release from GitHub
  --install       Install EVJ to LOCALAPPDATA, and add to User PATH
  --uninstall     Remove EVJ from LOCALAPPDATA, and clear User PATH
  --verify        Verify files, and checks SHA-256

Example:
  "evj hello.txt -o hello.bin" - Create binary file named "hello.bin" from "hello.txt" instructions
				`, evjVersion)
			os.Exit(0)
		}
	}
	return inputFile, outputFile, nil
}
