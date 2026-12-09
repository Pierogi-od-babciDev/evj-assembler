// ============================
//             EVJ
//  AUTHOR: PierogiDev
//  LICENSE: MIT License
//  VERSION: 1.1.0
// ============================

package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// Scripts for --update / -upd flag
type githubRelease struct {
	TagName string `json:"tag_name"`
	HTMLURL string `json:"html_url"`
	Assets  []struct {
		Name               string `json:"name"`
		BrowserDownloadURL string `json:"browser_download_url"`
	} `json:"assets"`
}

func checkForUpdates(currentVersion string) {
	url := "https://api." + "github.com" + "/repos/Pierogi-od-babciDev/evj-assembler/releases/latest"
	client := &http.Client{Timeout: 5 * time.Second}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		fmt.Printf("[STATUS: ERROR] Failed to create update request: %v\n", err)
		return
	}
	// GitHub API request header User-Agent
	req.Header.Set("User-Agent", "EVj-Assembler-CLI")

	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("[STATUS: ERROR] Could not connect to GitHub: %v\n", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		fmt.Printf("[STATUS: ERROR] GitHub API returned status:	%s\n", resp.Status)
		return
	}

	var release githubRelease
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		fmt.Printf("[STATUS: ERROR] Failed to parse GitHub response: %v\n", err)
		return
	}

	latest := strings.TrimPrefix(release.TagName, "v")
	current := strings.TrimPrefix(currentVersion, "v")

	if latest == current {
		fmt.Printf("[STATUS: OK] You are using the latest version of EVJ (%s)!\n", currentVersion)
	} else {
		fmt.Printf("[STATUS: WARN] A new version of EVJ is available: %s (current: %s)\n", release.TagName, currentVersion)
		fmt.Printf("Download it here: %s\n", release.HTMLURL)
		fmt.Print("Or install now using terminal [y/N]: ")

		var answer string
		fmt.Scanln(&answer)

		if answer == "y" || os.Args[0] == "Y" {
			for _, asset := range release.Assets {
				if asset.Name == "evj.exe" {
					fmt.Printf("[STATUS: INFO] Downloading latest evj.exe...\n")

					exePath, _ := os.Executable()
					oldPath := exePath + ".old"
					os.Remove(oldPath)
					if err := os.Rename(exePath, oldPath); err == nil {
						if err := downloadFile(asset.BrowserDownloadURL, exePath); err == nil {
							fmt.Printf("[STATUS: OK] Succesfully updated EVJ to %s!\n", release.TagName)
							return
						}
					}
				}
			}
			fmt.Println("[STATUS: ERROR] Could not find evj.exe in the latest release asstets.")
		} else {
			os.Exit(0)
		}
	}
}

func downloadFile(downloadURL string, destPath string) error {
	resp, err := http.Get(downloadURL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	out, err := os.Create(destPath)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	return err
}

// Script for --install flag
func installEVJ() {
	fmt.Println("[STATUS: WARN] This command uses: create folder (in LOCALAPPDATA), copy and paste 'evj.exe', adds 'evj' to local PATH.")
	fmt.Println("Do you want to run this command? [y/N]: ")

	var answer string
	fmt.Scanln(&answer)

	if answer == "y" || answer == "Y" {
		if runtime.GOOS != "windows" {
			fmt.Println("[STATUS: ERROR] --install is supported on Windows only.")
			return
		}

		localAppdata := os.Getenv("LOCALAPPDATA")
		if localAppdata == "" {
			fmt.Println("[STATUS: ERROR] Could not find LOCALAPPDATA directory.")
			return
		}

		installDir := filepath.Join(localAppdata, "evj-assembler")
		if err := os.MkdirAll(installDir, 0755); err != nil {
			fmt.Printf("[STATUS: ERROR] Failed to create directory: %v\n", err)
			return
		}

		exePath, err := os.Executable()
		if err != nil {
			fmt.Printf("[STATUS: ERROR] Could not locate current executable: %v\n", err)
			return
		}

		destPath := filepath.Join(installDir, "evj.exe")

		// Copying evj.exe to final destination
		scrFile, err := os.Open(exePath)
		if err != nil {
			fmt.Printf("[STATUS: ERROR] Failed to open source executable: %v\n", err)
			return
		}
		defer scrFile.Close()

		dstFile, err := os.Create(destPath)
		if err != nil {
			fmt.Printf("[STATUS: ERROR] Failed to create destination file: %v\n", err)
			return
		}
		defer dstFile.Close()

		if _, err := io.Copy(dstFile, scrFile); err != nil {
			fmt.Printf("[STATUS: ERROR] Failed to copy executable: %v\n", err)
			return
		}
		// Adding to local path, using powershell
		psCmd := fmt.Sprintf(`
			$dir = '%s'
			$path = [Environment]::GetEnvironmentVariable('Path', 'User')
			if ($path -notlike "*$dir*") {
				    [Environment]::SetEnvironmentVariable('Path', "$path;$dir", 'User')
			}
		`, installDir)

		cmd := exec.Command("powershell", "-NoProfile", "-Command", psCmd)
		if err := cmd.Run(); err != nil {
			fmt.Printf("[STATUS: WARN] Copied to %s, but failed to update PATH automatically: %v\n", destPath, err)
			return
		}

		fmt.Printf("[STATUS: OK] EVJ installed to: %s\n", destPath)
		fmt.Println("[STATUS: INFO] Added to User PATH. Restart your terminal to use 'evj' globally!")
	} else {
		fmt.Println("Installation cancelled.")
	}
}

// Script for --uninstall flag
func uninstallEVJ() {
	fmt.Println("[STATUS: WARN] This command will remove 'evj-assembler' from LOCALAPPDATA, and clean your User PATH. Also uninstall 'evj.exe'")
	fmt.Println("Do you want to run this command? [y/N]: ")

	var answer string
	fmt.Scanln(&answer)

	if answer == "y" || answer == "Y" {

		if runtime.GOOS != "windows" {
			fmt.Println("[STATUS: ERROR] --uninstall is supported on Windows only.")
			return
		}

		localAppdata := os.Getenv("LOCALAPPDATA")
		if localAppdata == "" {
			fmt.Println("[STATUS: ERROR] Could not find LOCALAPPDATA directory.")
			return
		}

		installDir := filepath.Join(localAppdata, "evj-assembler")

		// Delete folder from User PATH
		psCmd := fmt.Sprintf(`
			$dir = '%s'
			$path = [Environment]::GetEnvironmentVariable('Path', 'User')
			$newPath = ($path -split ';' | Where-Object { $_ -ne $dir -and $_ -ne '' }) -join ';'
			[Environment]::SetEnvironmentVariable('Path', $newPath, 'User')
			`, installDir)

		if err := exec.Command("powershell", "-NoProfile", "-Command", psCmd).Run(); err != nil {
			fmt.Printf("[STATUS: WARN] Failed to remove from PATH automatically: %v\n", err)
		}

		// Delete folder with evj.exe
		cmd := exec.Command("cmd", "/C", "timeout", "/T", "1", "/NOBREAK", ">nul", "&", "rmdir", "/S", "/Q", installDir)
		if err := cmd.Start(); err != nil {
			fmt.Printf("[STATUS: ERROR] Failed to schedule folder removal: %v\n", err)
			return
		}

		fmt.Println("[STATUS: OK] EVJ has been uninstalled and removed from User PATH.")
		os.Exit(0)
	}
}

// Script for --verify flag
func verifyEVJ(currentVersion string) {
	fmt.Println("Verifying evj files, and checksum...")

	exePath, err := os.Executable()
	if err != nil {
		fmt.Printf("[STATUS: ERROR] Could not locate executable: %v\n", err)
		return
	}

	file, err := os.Open(exePath)
	if err != nil {
		fmt.Printf("[STATUS: ERROR] Failed to open executable: %v\n", err)
		return
	}
	defer file.Close()

	// Checks local SHA-256 'evj.exe' file
	hasher := sha256.New()
	if _, err := io.Copy(hasher, file); err != nil {
		fmt.Printf("[STATUS: ERROR] Failed to calculate SHA-256: %v\n", err)
		return
	}
	localHash := fmt.Sprintf("%x", hasher.Sum(nil))
	fmt.Printf("[STATUS: INFO] Local SHA-256: %s\n", localHash)

	// Checking official SHA-256 with GitHub
	checksumURL := "https://" + "github.com" + "/Pierogi-od-babciDev/evj-assembler/releases/" + currentVersion + "/download/checksums.txt"
	resp, err := http.Get(checksumURL)
	if err != nil || resp.StatusCode != http.StatusOK {
		fmt.Println("[STATUS: WARN] Could not download official checksums.txt from GitHub.")
		return
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("[STATUS: ERROR] Failed to read checksums responce: %v\n", err)
		return
	}
	officialHash := strings.TrimSpace(string(bodyBytes))

	// Checks if localhash is the same as officialhash
	if localHash == officialHash {
		fmt.Println("[STATUS: OK] File intergrity verified! Official GitHub build matches SHA-256.")
	} else {
		fmt.Println("[STATUS: ERROR] SHA-256 MISMATCH! File may be corrupted, modified, or outdated.")
		fmt.Printf("  Official SHA-256: %s\n", officialHash)
	}
}
