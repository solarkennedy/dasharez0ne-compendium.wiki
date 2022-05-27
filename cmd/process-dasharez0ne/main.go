// Command twitter-archive provides a simple tool for fetching a user's
// timeline from Twitter.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/e-dard/gev"
	"github.com/g8rswimmer/go-twitter/v2"
)

type Config struct {
	ConsumerKey    string `json:"consumer_key" env:"TWITTER_CONSUMER_KEY"`
	ConsumerSecret string `json:"consumer_secret" env:"TWITTER_CONSUMER_SECRET"`
	AccessToken    string `json:"access_token" env:"TWITTER_ACCESS_TOKEN"`
	AccessSecret   string `json:"access_token_secret" env:"TWITTER_ACCESS_TOKEN_SECRET"`
}

type Archive struct {
	api     *twitter.Client
	user    string
	SinceId int64
	MaxId   int64
	Count   int64
	Tweets  []*twitter.TweetObj
}

func NewArchive(api *twitter.Client, sinceID int) *Archive {
	return &Archive{
		api:     api,
		user:    "@dasharez0ne",
		Count:   2500,
		SinceId: int64(sinceID),
		MaxId:   -1,
	}
}

// Params configures URL parameters for a request to the Twitter API.
func (a *Archive) Opts() twitter.UserTweetTimelineOpts {
	return twitter.UserTweetTimelineOpts{
		TweetFields: []twitter.TweetField{twitter.TweetFieldCreatedAt, twitter.TweetFieldAuthorID, twitter.TweetFieldConversationID, twitter.TweetFieldPublicMetrics, twitter.TweetFieldContextAnnotations},
		UserFields:  []twitter.UserField{twitter.UserFieldUserName},
		Expansions:  []twitter.Expansion{twitter.ExpansionAuthorID},
		MaxResults:  5,
	}
}

// fetchTweets recursively fetches tweets from a user's timeline, in batches
// of descending chronological order.
func (a *Archive) fetchTweets() error {
	timeline, err := a.api.UserTweetTimeline(context.Background(), a.user, a.Opts())
	if err != nil {
		return err
	}
	results := timeline.Raw.Tweets
	a.Tweets = append(a.Tweets, timeline.Raw.Tweets...)

	if len(results) > 0 {
		//a.MaxId = results[len(results)-1].ID - 1
		return a.fetchTweets()
	}
	return nil
}

func main() {
	i := flag.String("c", ".taconfig", "Location of tua JSON configuration.")
	sinceID := 1378034073126440966
	flag.Parse()

	var c Config
	// Attempt to read configuration from file
	fd, err := os.Open(*i)
	if err != nil {
		if *i != ".taconfig" {
			log.Fatal(err)
		}
	} else {
		defer fd.Close()
		if err := json.NewDecoder(fd).Decode(&c); err != nil {
			log.Fatal(err)
		}
	}

	if err := gev.Unmarshal(&c); err != nil {
		log.Fatal(err)
	}

	api := &twitter.Client{
		Authorizer: authorize{
			Token: c.AccessToken,
		},
		Client: http.DefaultClient,
		Host:   "https://api.twitter.com",
	}

	archive := NewArchive(api, sinceID)
	if err := archive.fetchTweets(); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Fetched %d raw tweets...\n", len(archive.Tweets))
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
