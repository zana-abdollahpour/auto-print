package pkg

import (
	"fmt"
	"log"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

const (
	pollInterval   = 500 * time.Millisecond
	spoolerTimeout = 30 * time.Second
)

// PrintResult is returned once the print job is fully done
// (spooler cleared) or has failed.
type PrintResult struct {
	Printer string
	Err     error
}

// PrintImage sends the print job to the given printer and blocks until
// the Windows spooler reports that the job has cleared (or times out).
//
// This function is synchronous and concurrency-safe.
// Parallelism is handled by the caller.
func PrintImage(printerName string, templateFile string, logger *log.Logger) PrintResult {
	if runtime.GOOS != "windows" {
		return PrintResult{
			Printer: printerName,
			Err:     fmt.Errorf("PrintImage is Windows-only (current OS: %s)", runtime.GOOS),
		}
	}

	psScript := fmt.Sprintf(`
$ErrorActionPreference = "Stop"

$imgPath = "%s"
$prnName = "%s"

Add-Type -AssemblyName System.Drawing

$image = [System.Drawing.Image]::FromFile($imgPath)

$doc = New-Object System.Drawing.Printing.PrintDocument
$doc.PrinterSettings.PrinterName = $prnName

if (-not $doc.PrinterSettings.IsValid) {
	throw "Printer not found or not valid: $prnName"
}

$doc.add_PrintPage({
	param($sender, $e)

	$pageRect = $e.MarginBounds

	$scaleX = $pageRect.Width  / $image.Width
	$scaleY = $pageRect.Height / $image.Height
	$scale  = if ($scaleX -lt $scaleY) { $scaleX } else { $scaleY }

	$newW = [int]($image.Width  * $scale)
	$newH = [int]($image.Height * $scale)

	$offsetX = ($pageRect.Width  - $newW) / 2
	$offsetY = ($pageRect.Height - $newH) / 2

	$dest = [System.Drawing.Rectangle]::new(
		$pageRect.X + [int]$offsetX,
		$pageRect.Y + [int]$offsetY,
		$newW,
		$newH
	)

	$e.Graphics.DrawImage($image, $dest)
})

$doc.Print()
$doc.Dispose()
$image.Dispose()

Write-Host "Print job sent to '$prnName' successfully."
`, templateFile, printerName)

	cmd := exec.Command(
		"powershell",
		"-NoProfile",
		"-NonInteractive",
		"-ExecutionPolicy", "Bypass",
		"-Command", psScript,
	)

	output, err := cmd.CombinedOutput()
	if err != nil {
		logger.Printf("PowerShell output for %s: %s", printerName, string(output))
		return PrintResult{
			Printer: printerName,
			Err:     fmt.Errorf("print failed: %w — output: %s", err, string(output)),
		}
	}

	logger.Printf(
		"PowerShell output for %s: %s",
		printerName,
		strings.TrimSpace(string(output)),
	)

	// Job is now in the spooler — poll until it clears
	if err := waitForJobCompletion(printerName); err != nil {
		logger.Printf("WARNING spooler wait for %s: %v", printerName, err)
		// Not fatal: the job was accepted successfully
	}

	return PrintResult{Printer: printerName, Err: nil}
}

// waitForJobCompletion polls Get-PrintJob every 500 ms until no jobs remain
// for the given printer, or the 30-second timeout is hit.
func waitForJobCompletion(printerName string) error {
	deadline := time.Now().Add(spoolerTimeout)

	psScript := fmt.Sprintf(`
(Get-PrintJob -PrinterName "%s" |
 Where-Object { $_.JobStatus -ne 'Completed' -and $_.JobStatus -ne 'Deleting' } |
 Measure-Object).Count
`, printerName)

	for time.Now().Before(deadline) {
		cmd := exec.Command(
			"powershell",
			"-NoProfile",
			"-NonInteractive",
			"-Command", psScript,
		)

		out, err := cmd.Output()
		if err != nil {
			// Transient spooler issues — keep polling
			time.Sleep(pollInterval)
			continue
		}

		if strings.TrimSpace(string(out)) == "0" {
			return nil // spooler is clear
		}

		time.Sleep(pollInterval)
	}

	return fmt.Errorf(
		"spooler timeout (%s) waiting for jobs on %s to clear",
		spoolerTimeout,
		printerName,
	)
}
