package main

import (
	"fmt"
	"net/url"
	"strconv"
)

func (a *archive) postReplies() error {
	entries := loadWikiEntries()
	count := 0
	for _, entry := range entries {
		if count >= 1 {
			break
		}
		if !needsPostReply(entry) {
			continue
		}
		a.postReply(entry)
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
	r := entry["tweet_reply_id"]
	if r == nil {
		return false
	}
	return r.(bool)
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

func (a *archive) postReply(e WikiEntry) {
	status, values := generateReplyStatus(e)
	fmt.Printf("Need to post a new tweet reply to:\n%+v\n%+v\n", status, values)
	// t, err := a.api.PostTweet(status, values)
	// if err != nil {
	// 	print(err)
	// 	return
	// }
	// e["tweet_reply_id"] = t.Id
}

func getWikiTweetID(e WikiEntry) string {
	i := e["tweet_id"].(int)
	return strconv.Itoa(i)
}

func generateReplyStatus(e WikiEntry) (string, url.Values) {
	status := generateStatus(e)
	values := url.Values{}
	tweet_id := getWikiTweetID(e)
	values["in_reply_to_status_id"] = []string{tweet_id}
	return status, values
}

func generateStatus(e WikiEntry) string {
	id := e["id"].(int)
	caption := e["caption"].(string)
	return fmt.Sprintf(`compendium entry: https://dsz.xkyle.com/macro/%d
caption: %s`, id, caption)
}
