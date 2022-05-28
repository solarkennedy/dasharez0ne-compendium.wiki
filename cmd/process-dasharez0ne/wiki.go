package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/g8rswimmer/go-twitter/v2"
	"gopkg.in/yaml.v2"
)

type WikiEntry map[string]interface{}

func fileExists(f string) bool {
	if _, err := os.Stat(f); errors.Is(err, os.ErrNotExist) {
		return false
	}
	return true
}

func isIgnored(tweet *twitter.TweetObj) bool {
	return fileExists(getIgnoreFilename(tweet))
}

func getIgnoreFilename(tweet *twitter.TweetObj) string {
	shortID := tweetToWikiID(tweet)
	ignoreFile := path.Join("macros", shortID+".ignore")
	return ignoreFile
}

func tweetToWikiID(tweet *twitter.TweetObj) string {
	createdAt, err := time.Parse(time.RFC3339, tweet.CreatedAt)
	if err != nil {
		panic(err)
	}
	n := createdAt.Unix()
	return strconv.Itoa(int(n))
}

func wikiEntryExistsAlready(tweet *twitter.TweetObj) bool {
	return fileExists(getMacroFilename(tweet))
}

func getMacroFilename(tweet *twitter.TweetObj) string {
	shortID := tweetToWikiID(tweet)
	return path.Join("macros", shortID+".md")
}

func tweetHasImage(tweet *twitter.TweetObj) bool {
	if tweet.Attachments == nil {
		return false
	}
	return len(tweet.Attachments.MediaKeys) > 0
}

func touchIgnoreFile(tweet *twitter.TweetObj) {
	f := getIgnoreFilename(tweet)
	t := tweetToURL(tweet)
	writeContents(t, f)
}

func writeContents(t string, f string) {
	err := os.WriteFile(f, []byte(t), 0644)
	if err != nil {
		panic(err)
	}
}

func (e WikiEntry) writeMD() {
	data, err := yaml.Marshal(&e)
	if err != nil {
		log.Fatal(err)
	}
	id := e["id"].(int)
	f := fmt.Sprintf("macros/%d.md", id)

	mdImage := fmt.Sprintf("![](%s)", e["image"].(string))

	mdData := append([]byte("---\n"), data...)
	mdData = append(mdData, []byte("---\n")...)
	mdData2 := append(mdData, []byte(mdImage)...)

	err2 := ioutil.WriteFile(f, mdData2, 0)
	if err2 != nil {
		log.Fatal(err)
	}
}

func prependForYaml(t string) string {
	out := ""
	scanner := bufio.NewScanner(strings.NewReader(t))
	for scanner.Scan() {
		out = out + "  " + strings.TrimSpace(scanner.Text()) + "\n"
	}
	return out
}

func (a *archive) getBigImageUrl(tweet *twitter.TweetObj) string {
	media_key := tweet.Attachments.MediaKeys[0]
	url := a.lookupMedia(media_key)
	return strings.Replace(url, ".jpg", "?format=jpg&name=large", -1)
}

func (a *archive) lookupMedia(mediaKey string) string {
	for _, m := range a.media {
		if m.Key == mediaKey {
			return m.URL
		}
	}
	panic("Couldn't find media key")
}

func (a *archive) writePlaceHolderWikiEntry(tweet *twitter.TweetObj) {
	bigImage := a.getBigImageUrl(tweet)
	originalText := prependForYaml(tweet.Text)
	url := tweetToURL(tweet)
	date := tweet.CreatedAt
	dateStr := date
	tweet_id := tweet.ID

	t := fmt.Sprintf(`---
caption: |
  Please caption me as close to verbatium as possible. This is yaml so indent with two spaces on each line.
date: "%s"
id: %s
tweet_id: %s
image: "%s"
original_text: |
%s
tags:
  - untagged
url: "%s"
---
![](%s)
`, dateStr, tweetToWikiID(tweet), tweet_id, bigImage, originalText, url, bigImage)

	f := getMacroFilename(tweet)
	fmt.Print("N")
	writeContents(t, f)
}

func (a *archive) primeWikiEntry(tweet *twitter.TweetObj) {
	if !tweetHasImage(tweet) {
		touchIgnoreFile(tweet)
		return
	}
	a.writePlaceHolderWikiEntry(tweet)
}

func (a *archive) primeWiki() error {
	fmt.Printf("Processing %d raw tweets...\n", len(a.tweets))
	for _, tweet := range a.tweets {
		if isIgnored(tweet) {
			fmt.Print(".")
			continue
		}

		if wikiEntryExistsAlready(tweet) {
			fmt.Print(".")
			continue
		}

		a.primeWikiEntry(tweet)
	}
	fmt.Println("   Done.")
	return nil
}

func loadEntry(f string) WikiEntry {
	yamlFile, err := ioutil.ReadFile(f)
	if err != nil {
		panic(err)
	}
	w := WikiEntry{}
	yamlParts := strings.Split(string(yamlFile), "---\n")
	if len(yamlParts) != 3 {
		panic("Wtf")
	}

	firstYamlEntry := yamlParts[1]
	err = yaml.Unmarshal([]byte(firstYamlEntry), w)
	if err != nil {
		panic(fmt.Errorf("Panic when parsing the yaml from %s: %w", f, err))
	}
	return w
}

func entryToId(f string) int {
	base := strings.TrimSuffix(f, filepath.Ext(f))
	id, err := strconv.Atoi(path.Base(base))
	if err != nil {
		panic(err)
	}
	return id
}

func (a *archive) publishData() error {
	entries := loadWikiEntries()
	fmt.Printf("Writing all %d wiki entries to json...", len(entries))
	writeDataJson(entries)
	fmt.Println("   Done.")
	return nil
}

func loadWikiEntries() []WikiEntry {
	matches, err := filepath.Glob("macros/*.md")
	if err != nil {
		panic(err)
	}

	entries := []WikiEntry{}
	for _, match := range matches {
		entry := loadEntry(match)
		id := entryToId(match)
		entry["id"] = id
		entries = append(entries, entry)
	}
	return entries
}

func writeDataJson(entries []WikiEntry) {
	file, err := json.MarshalIndent(entries, "", " ")
	if err != nil {
		panic(err)
	}

	err = ioutil.WriteFile("data.json", file, 0644)
	if err != nil {
		panic(err)
	}
}
