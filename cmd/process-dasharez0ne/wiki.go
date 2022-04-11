package main

import (
	"errors"
	"fmt"
	"os"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/ChimeraCoder/anaconda"
)

func fileExists(f string) bool {
	if _, err := os.Stat(f); errors.Is(err, os.ErrNotExist) {
		return false
	}
	return true
}

func isIgnored(id int64) bool {
	return fileExists(getIgnoreFilename(id))
}

func getIgnoreFilename(id int64) string {
	shortID := idToShortID(id)
	ignoreFile := path.Join("macros", shortID+".ignored")
	return ignoreFile
}

func idToShortID(num int64) string {
	num = num / 1_000_000_000
	return strconv.Itoa(int(num))
}

func wikiEntryExistsAlready(id int64) bool {
	return fileExists(getMacroFilename(id))
}

func getMacroFilename(id int64) string {
	shortID := idToShortID(id)
	return path.Join("macros", shortID+".md")
}

func tweetHasImage(tweet anaconda.Tweet) bool {
	return len(tweet.Entities.Media) > 0
}

func touchIgnoreFile(id int64) {
	f := getIgnoreFilename(id)
	_, err := os.OpenFile(f, os.O_RDONLY|os.O_CREATE, 0666)
	if err != nil {
		panic(err)
	}
}

func getBigImage(url string) string {
	return strings.Replace(url, ".jpg", "?format=jpg&name=large", -1)

}

func writeContents(t string, f string) {
	err := os.WriteFile(f, []byte(t), 0644)
	if err != nil {
		panic(err)
	}
}

func writePlaceHolderWikiEntry(tweet anaconda.Tweet) {
	image := tweet.Entities.Media[0].Media_url_https
	bigImage := getBigImage(image)
	originalText := tweet.Text
	url := tweet.Entities.Media[0].Url
	date, _ := tweet.CreatedAtTime()
	dateStr := date.Format(time.RFC3339)

	t := fmt.Sprintf(`
---
original_text: "%s"
url: "%s"
date: %s
tags:
  - untagged
  - uncaptioned
image: "%s"
caption: |
  Please caption me as close to verbatium as possible. This is yaml so indent with two spaces on each line.
---
![](%s)
`, originalText, dateStr, url, bigImage, bigImage)

	f := getMacroFilename(tweet.Id)
	writeContents(t, f)

}

func writeDupeEntry(tweet anaconda.Tweet, dupeId int) {
	// TODO
}

func getDupeId(tweet anaconda.Tweet) int {
	// TODO
	return 0
}

func primeWikiEntry(tweet anaconda.Tweet) {
	if !tweetHasImage(tweet) {
		touchIgnoreFile(tweet.Id)
		return
	}

	if dupeId := getDupeId(tweet); dupeId != 0 {
		writeDupeEntry(tweet, dupeId)
		return
	}

	writePlaceHolderWikiEntry(tweet)
}

func (a *Archive) primeWiki() error {
	for _, tweet := range a.Tweets {
		if isIgnored(tweet.Id) {
			fmt.Print(".")
			continue
		}

		if wikiEntryExistsAlready(tweet.Id) {
			fmt.Print(".")
			continue
		}

		primeWikiEntry(tweet)
	}
	return nil
}
