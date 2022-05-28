package main

import (
	"bufio"
	"bytes"
	"fmt"
	"log"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

const (
	dupeCommand = "/bin/findimagedupes -f .dupes.fingerprint --prune --threshold=90% --add -R images/"
)

func (a *archive) findDupes() error {
	fmt.Println("Processing duplicates...")

	sort.Slice(a.tweets, func(i, j int) bool {
		return a.tweets[i].ID < a.tweets[j].ID
	})

	entries := loadWikiEntries()
	dupeReport := getDupeReport(entries)

	for _, dupe := range dupeReport {
		if len(dupe) < 2 {
			continue
		}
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
	e["dupe_of"] = dupeId
	e["caption"] = ""
	e["tags"] = []string{"dupe"}
	fmt.Print("D")
	e.writeMD()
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

func isDupe(e WikiEntry) bool {
	return e["dupe_of"] != nil
}

func getDupeCaption(e WikiEntry, entries []WikiEntry) string {
	dupeID := e["dupe_of"].(int)
	origEntry := findEntry(dupeID, entries)
	return origEntry["caption"].(string)
}

func findEntry(id int, entries []WikiEntry) WikiEntry {
	for _, e := range entries {
		if e["id"] == id {
			return e
		}
	}
	panic("couldn't find entry")
}
