package main

import (
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"autoprint/config"
	"autoprint/pkg"
)

type printResult struct {
	printer string
	err     error
}

func main() {
	logFile, err := pkg.CreateLogFile()
	if err != nil {
		log.Fatal(err)
	}
	defer logFile.Close()

	logger := log.New(logFile, "", log.LstdFlags)
	logger.Printf("=== Starting daily print ===")

	fmt.Printf("Starting daily print at %s\n", time.Now().Format("2006-01-02 15:04:05"))
	fmt.Printf("Log file: %s\n\n", logFile.Name())

	// Load and validate printers
	printers, err := pkg.LoadPrinters(config.PrintersFile)
	if err != nil {
		logger.Printf("FATAL: %v\n", err)
		fmt.Printf("FATAL: %v\n", err)
		os.Exit(1)
	}
	if len(printers) == 0 {
		msg := "no printers matched the prefixes in printers.txt"
		logger.Printf("FATAL: %s", msg)
		fmt.Println("FATAL:", msg)
		os.Exit(1)
	}

	fmt.Printf("Loaded %d printer(s):\n", len(printers))
	for _, p := range printers {
		fmt.Printf("  - %s\n", p)
	}
	fmt.Println()

	// Validate template image
	if _, err := os.Stat(config.TemplateFile); os.IsNotExist(err) {
		msg := fmt.Sprintf("template image not found: %s", config.TemplateFile)
		logger.Printf("FATAL: %s", msg)
		fmt.Println("FATAL:", msg)
		os.Exit(1)
	}

	// Parallel print execution
	results := make(chan printResult, len(printers))
	var wg sync.WaitGroup

	for i, printer := range printers {
		wg.Add(1)

		go func(i int, printer string) {
			defer wg.Done()

			fmt.Printf("[%d/%d] Printing to: %s...\n", i+1, len(printers), printer)

			// PrintImage is now synchronous
			result := pkg.PrintImage(printer, config.TemplateFile, logger)

			results <- printResult{
				printer: printer,
				err:     result.Err,
			}
		}(i, printer)
	}

	// Close results channel once all printers are done
	go func() {
		wg.Wait()
		close(results)
	}()

	successCount := 0
	failCount := 0

	for res := range results {
		if res.err != nil {
			fmt.Printf("FAILED: %s — %v\n", res.printer, res.err)
			logger.Printf("ERROR printing to %s: %v\n", res.printer, res.err)
			failCount++
		} else {
			fmt.Printf("SUCCESS: %s\n", res.printer)
			logger.Printf("SUCCESS: Printed to %s\n", res.printer)
			successCount++
		}
	}

	summary := fmt.Sprintf(
		"\nCompleted: %d successful, %d failed out of %d printers",
		successCount,
		failCount,
		len(printers),
	)

	fmt.Println(summary)
	logger.Printf("%s", summary)
	logger.Printf("=== Finished daily print ===\n")
}
