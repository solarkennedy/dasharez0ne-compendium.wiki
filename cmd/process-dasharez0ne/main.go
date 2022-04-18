// Command twitter-archive provides a simple tool for fetching a user's
// timeline from Twitter.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/url"
	"os"

	"github.com/ChimeraCoder/anaconda"
	"github.com/e-dard/gev"
)

type Config struct {
	ConsumerKey    string `json:"consumer_key" env:"TWITTER_CONSUMER_KEY"`
	ConsumerSecret string `json:"consumer_secret" env:"TWITTER_CONSUMER_SECRET"`
	AccessToken    string `json:"access_token" env:"TWITTER_ACCESS_TOKEN"`
	AccessSecret   string `json:"access_token_secret" env:"TWITTER_ACCESS_TOKEN_SECRET"`
}

type Archive struct {
	api     *anaconda.TwitterApi
	user    string
	SinceId int64
	MaxId   int64
	Count   int64
	Tweets  []anaconda.Tweet
}

func NewArchive(api *anaconda.TwitterApi, sinceID int) *Archive {
	return &Archive{
		api:     api,
		user:    "@dasharez0ne",
		Count:   2500,
		SinceId: int64(sinceID),
		MaxId:   -1,
	}
}

// Params configures URL parameters for a request to the Twitter API.
func (a *Archive) Params() url.Values {
	v := url.Values(make(map[string][]string))
	v.Add("screen_name", a.user)
	v.Add("count", fmt.Sprintf("%d", a.Count))
	v.Add("include_rts", fmt.Sprintf("%v", false))
	v.Add("exclude_replies", fmt.Sprintf("%v", true))

	if a.SinceId > -1 {
		v.Add("since_id", fmt.Sprintf("%d", a.SinceId))
	}
	if a.MaxId > -1 {
		v.Add("max_id", fmt.Sprintf("%d", a.MaxId))
	}
	return v
}

// fetchTweets recursively fetches tweets from a user's timeline, in batches
// of descending chronological order.
func (a *Archive) fetchTweets() error {
	results, err := a.api.GetUserTimeline(a.Params())
	if err != nil {
		return err
	}
	a.Tweets = append(a.Tweets, results...)

	if len(results) > 0 {
		a.MaxId = results[len(results)-1].Id - 1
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

	anaconda.SetConsumerKey(c.ConsumerKey)
	anaconda.SetConsumerSecret(c.ConsumerSecret)
	api := anaconda.NewTwitterApi(c.AccessToken, c.AccessSecret)

	ok, err := api.VerifyCredentials()
	if err != nil {
		log.Fatal(err)
	} else if !ok {
		log.Fatal("Credentials could not be verified.")
	}

	archive := NewArchive(api, sinceID)
	if err := archive.fetchTweets(); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Processing %d raw tweets...\n", len(archive.Tweets))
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
	if err := archive.publishData(); err != nil {
		log.Fatal(err)
	}
	if err := archive.postReplies(); err != nil {
		log.Fatal(err)
	}
}
