package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
)

func needsCaptioning(entry WikiEntry) bool {
	caption := entry["caption"]
	if caption == nil {
		return true
	}
	return strings.Contains(caption.(string), "Please caption") || caption.(string) == ""
}

func printCaptionCSV() {
	fmt.Printf("image_url\n")
	entries := loadWikiEntries()
	for _, entry := range entries {
		if needsCaptioning(entry) {
			fmt.Printf("%s\n", entry["image"].(string))
		}
	}
}

func loadMturkResults() {
	f, err := os.Open("mturk/results.csv")
	if err != nil {
		fmt.Printf("Error reading results.csv: %s\n", err)
		return
	}
	defer f.Close()

	csvReader := csv.NewReader(f)
	csvReader.FieldsPerRecord = -1
	data, err := csvReader.ReadAll()
	if err != nil {
		log.Fatalf("Error parsing results.csv: %s\n", err)
		return
	}
	entries := loadWikiEntries()
	for _, d := range data {
		replaceCaption(d, entries)
	}
}

func replaceCaption(d []string, entries []WikiEntry) {
	if len(d) < 29 {
		fmt.Printf("less than 30? %+v\n", d)
		return
	}
	image := d[27]
	caption := strings.ReplaceAll(d[28], "\r", "\n")
	for _, e := range entries {
		if e["image"] == image {
			e["caption"] = caption
			e.writeMD()
		}
	}
}

func resultsExists() bool {
	if _, err := os.Stat("mturk/results.csv"); err == nil {
		return true
	} else if errors.Is(err, os.ErrNotExist) {
		return false
	} else {
		return false
	}
}

func (a *archive) bulkCaptionMacros() error {
	if !resultsExists() {
		return nil
	}
	fmt.Println("Loading mturk caption result...")
	loadMturkResults()
	printCaptionCSV()
	fmt.Println("   Done.")
	return nil
}
