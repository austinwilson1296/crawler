package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("no website provided")
		os.Exit(1)
	}
	if len(os.Args) > 4 {
		fmt.Println("too many arguments provided")
		os.Exit(1)
	}
	rawBaseURL := os.Args[1]
	maxPages,err := strconv.Atoi((os.Args[3]))
	if err != nil {
		fmt.Printf("Error - strconv.Atoi: %v", err)
		return
	}
	maxConcurrency,err := strconv.Atoi(os.Args[2])
	if err != nil {
		fmt.Printf("Error - strconv.Atoi: %v", err)
		return
	}

	
	cfg, err := configure(rawBaseURL, maxConcurrency,maxPages)
	if err != nil {
		fmt.Printf("Error - configure: %v", err)
		return
	}

	fmt.Printf("starting crawl of: %s...\n", rawBaseURL)

	cfg.wg.Add(1)
	go cfg.crawlPage(rawBaseURL)
	cfg.wg.Wait()

	for normalizedURL, count := range cfg.pages {
		fmt.Printf("%d - %s\n", count, normalizedURL)
	}
	writeCSVRport(cfg.pages,"report.csv")
}