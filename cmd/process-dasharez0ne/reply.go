package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/g8rswimmer/go-twitter/v2"
)

func (a *archive) postReplies() error {
	entries := loadWikiEntries()
	count := 0
	for _, entry := range entries {
		if count >= 10 {
			break
		}
		if !needsPostReply(entry) {
			continue
		}
		a.postReply(entry, entries)
		count++
	}
	return nil
}

func needsPostReply(e WikiEntry) bool {
	if needsCaptioning(e) {
		return false
	}
	if needsTagging(e) {
		return false
	}
	if hasTweetReply(e) {
		return false
	}
	if !hasTweetID(e) {
		return false
	}
	return true
}

func hasTweetReply(entry WikiEntry) bool {
	return entry["tweet_reply_id"] != nil
}

func hasTweetID(entry WikiEntry) bool {
	r := entry["tweet_id"]
	return r != nil
}

func needsTagging(entry WikiEntry) bool {
	r := entry["tags"]
	if r == nil {
		return false
	}
	tags := interfaceArrayToStringSlice(r.([]interface{}))
	return stringInSlice("untagged", tags)
}

func interfaceArrayToStringSlice(input []interface{}) []string {
	r := []string{}
	for _, e := range input {
		r = append(r, e.(string))
	}
	return r
}

func (a *archive) postReply(e WikiEntry, entries []WikiEntry) {
	status := generateStatus(e, entries)
	tweet_id := getWikiTweetID(e)
	fmt.Printf("Need to post a new tweet reply to https://twitter.com/dasharez0ne/status/%s :\n%+v\n", tweet_id, status)
	req := twitter.CreateTweetRequest{
		Text: status,
		Reply: &twitter.CreateTweetReply{
			InReplyToTweetID: tweet_id,
		},
	}
	if askForConfirmation("Post it???") {
		tweetResponse, err := a.api.CreateTweet(context.Background(), req)
		if err != nil {
			log.Panicf("create tweet error: %v", err)
		}
		fmt.Printf("Posted: https://twitter.com/Dasharez0neC/status/%s\n", tweetResponse.Tweet.ID)
		n, err := strconv.ParseInt(tweetResponse.Tweet.ID, 10, 64)
		if err != nil {
			panic("not an int?")
		}
		e["tweet_reply_id"] = n
		e.writeMD()
	}
}

func getWikiTweetID(e WikiEntry) string {
	i := e["tweet_id"].(int)
	return strconv.Itoa(i)
}

func generateStatus(e WikiEntry, entries []WikiEntry) string {
	id := e["id"].(int)
	caption := e["caption"].(string)
	if isDupe(e) {
		caption = getDupeCaption(e, entries)
	}
	return fmt.Sprintf(`caption:
%s

https://dsz.xkyle.com/macro/%d
`, caption, id)
}

func askForConfirmation(s string) bool {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Printf("%s [y/n]: ", s)

		response, err := reader.ReadString('\n')
		if err != nil {
			log.Fatal(err)
		}

		response = strings.ToLower(strings.TrimSpace(response))

		if response == "y" || response == "yes" {
			return true
		} else if response == "n" || response == "no" {
			return false
		}
	}
}
