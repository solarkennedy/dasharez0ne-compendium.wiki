package main

import (
	"bufio"
	"bytes"
	"fmt"
	"log"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const (
	dupeCommand = "/bin/findimagedupes -f .dupes.fingerprint --prune --threshold=99% --add -R images/"
)

func (a *Archive) findDupes() error {
	fmt.Println("Processing duplicates...")

	sort.Slice(a.Tweets, func(i, j int) bool {
		return a.Tweets[i].Id < a.Tweets[j].Id
	})

	entries := loadWikiEntries()
	dupeReport := getDupeReport(entries)

	for _, dupe := range dupeReport {
		if len(dupe) < 2 {
			//fmt.Printf("<2 dupe? %+v\n", dupe)
			continue
		}

		//fmt.Printf("%+v look like dupes of %d\n", dupe[1:], dupe[0])

		orig := dupe[0]
		for _, d := range dupe[1:] {
			e := id2Entry(d, entries)
			writeDupeEntry(e, orig)
		}
	}
	fmt.Println("   Done.")
	return nil
}

func id2Entry(id int, entries []WikiEntry) WikiEntry {
	for _, e := range entries {
		if e["id"].(int) == id {
			return e
		}
	}
	panic("couldn't find dupe entry?")
}

func writeDupeEntry(e WikiEntry, dupeId int) {
	originalText := prependForYaml(e["original_text"].(string))
	url := e["url"].(string)
	dateStr, ok := e["date"].(string)
	if !ok {
		dateStr = ""
	}
	id := e["id"].(int)
	bigImage := e["image"].(string)
	t := fmt.Sprintf(`---
caption: ""
date: "%s"
dupe_of: %d
id: %d
image: "%s"
original_text: |
%s
tags:
  - dupe
url: "%s"
---
![](%s)
`, dateStr, dupeId, id, bigImage, originalText, url, bigImage)

	f := path.Join("macros", strconv.Itoa(id)+".md")
	fmt.Print("D")
	writeContents(t, f)
}

func getDupeReport(entries []WikiEntry) [][]int {
	report := [][]int{}
	c := strings.Split(dupeCommand, " ")
	out, err := exec.Command(c[0], c[1:]...).Output()
	if err != nil {
		log.Fatal(err)
	}
	scanner := bufio.NewScanner(bytes.NewReader(out))
	for scanner.Scan() {
		d := []int{}
		for _, f := range strings.Split(scanner.Text(), " ") {
			i := fileToId(f, entries)
			if i != 0 {
				d = append(d, i)
			}
		}
		sort.Slice(d[:], func(i, j int) bool {
			return d[i] < d[j]
		})
		report = append(report, d)
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
	return report
}

func fileToId(f string, entries []WikiEntry) int {
	b := filepath.Base(f)
	t := strings.TrimSuffix(b, filepath.Ext(b))
	for _, e := range entries {
		url := e["image"].(string)
		if strings.Contains(url, t) {
			return e["id"].(int)
		}
	}
	//log.Panicf("We couldn't find a tweet referencing %s", t)
	return 0
}
