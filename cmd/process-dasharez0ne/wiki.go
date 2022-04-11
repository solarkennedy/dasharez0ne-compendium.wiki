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

	"github.com/ChimeraCoder/anaconda"
	"gopkg.in/yaml.v2"
)

type WikiEntry map[string]interface{}

func fileExists(f string) bool {
	if _, err := os.Stat(f); errors.Is(err, os.ErrNotExist) {
		return false
	}
	return true
}

func isIgnored(tweet anaconda.Tweet) bool {
	return fileExists(getIgnoreFilename(tweet))
}

func getIgnoreFilename(tweet anaconda.Tweet) string {
	shortID := tweetToWikiID(tweet)
	ignoreFile := path.Join("macros", shortID+".ignore")
	return ignoreFile
}

func tweetToWikiID(tweet anaconda.Tweet) string {
	createdAt, _ := tweet.CreatedAtTime()
	n := createdAt.Unix()
	return strconv.Itoa(int(n))
}

func wikiEntryExistsAlready(tweet anaconda.Tweet) bool {
	return fileExists(getMacroFilename(tweet))
}

func getMacroFilename(tweet anaconda.Tweet) string {
	shortID := tweetToWikiID(tweet)
	return path.Join("macros", shortID+".md")
}

func tweetHasImage(tweet anaconda.Tweet) bool {
	return len(tweet.Entities.Media) > 0
}

func touchIgnoreFile(tweet anaconda.Tweet) {
	f := getIgnoreFilename(tweet)
	_, err := os.OpenFile(f, os.O_RDONLY|os.O_CREATE, 0666)
	if err != nil {
		panic(err)
	}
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
		out = out + "  " + scanner.Text() + "\n"
	}
	return out
}

func getBigImageUrl(tweet anaconda.Tweet) string {
	url := tweet.Entities.Media[0].Media_url_https
	return strings.Replace(url, ".jpg", "?format=jpg&name=large", -1)
}

func writePlaceHolderWikiEntry(tweet anaconda.Tweet) {
	bigImage := getBigImageUrl(tweet)
	originalText := prependForYaml(tweet.Text)
	url := tweet.Entities.Media[0].Url
	date, _ := tweet.CreatedAtTime()
	dateStr := date.Format(time.RFC3339)

	t := fmt.Sprintf(`---
caption: |
  Please caption me as close to verbatium as possible. This is yaml so indent with two spaces on each line.
date: "%s"
id: %s
image: "%s"
original_text: |
%s
tags:
  - untagged
url: "%s"
---
![](%s)
`, dateStr, tweetToWikiID(tweet), bigImage, originalText, url, bigImage)

	f := getMacroFilename(tweet)
	fmt.Print("N")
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
		touchIgnoreFile(tweet)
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
		if isIgnored(tweet) {
			fmt.Print(".")
			continue
		}

		if wikiEntryExistsAlready(tweet) {
			fmt.Print(".")
			continue
		}

		primeWikiEntry(tweet)
	}
	fmt.Print("\n")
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

func (a *Archive) publishData() error {
	entries := loadWikiEntries()
	writeDataJson(entries)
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
