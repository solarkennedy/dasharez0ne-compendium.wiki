package main

import (
	"fmt"
	"strings"
)

func needsCaptioning(entry WikiEntry) bool {
	caption := entry["caption"]
	if caption == nil {
		return true
	}
	return strings.Contains(caption.(string), "Please caption")
}

func (a *Archive) captionMacros() error {
	entries := loadWikiEntries()
	for _, entry := range entries {
		if needsCaptioning(entry) {
			fmt.Printf("%+v needs captioning\n", entry)
		}
	}
	return nil
}
