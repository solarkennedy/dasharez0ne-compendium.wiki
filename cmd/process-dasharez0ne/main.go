// Command twitter-archive provides a simple tool for fetching a user's
// timeline from Twitter.
package main

import (
	"fmt"
	"log"
)

func main() {
	api := newTwitterAPI()
	archive := newArchive(api)
	if err := archive.fetchTweets(); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Fetched %d raw tweets...\n", len(archive.tweets))
	if err := archive.primeWiki(); err != nil {
		log.Fatal(err)
	}
	if err := archive.mirrorImages(); err != nil {
		log.Fatal(err)
	}
	if err := archive.findDupes(); err != nil {
		log.Fatal(err)
	}
	if err := archive.bulkCaptionMacros(); err != nil {
		log.Fatal(err)
	}
	if err := archive.processMturkCaptionJobs(); err != nil {
		log.Fatal(err)
	}
	if err := archive.uploadMtrukCaptionJobs(); err != nil {
		log.Fatal(err)
	}
	if err := archive.postReplies(); err != nil {
		log.Fatal(err)
	}
	if err := archive.publishData(); err != nil {
		log.Fatal(err)
	}
}
