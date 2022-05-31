package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"io/ioutil"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/e-dard/gev"
	"github.com/g8rswimmer/go-twitter/v2"
)

type twitterAuthConfig struct {
	ConsumerKey    string `json:"consumer_key" env:"TWITTER_CONSUMER_KEY"`
	ConsumerSecret string `json:"consumer_secret" env:"TWITTER_CONSUMER_SECRET"`
	AccessToken    string `json:"access_token" env:"TWITTER_ACCESS_TOKEN"`
	AccessSecret   string `json:"access_token_secret" env:"TWITTER_ACCESS_TOKEN_SECRET"`
	ClientID       string `json:"client_id"`
	ClientSecret   string `json:"client_secret"`
	BearerToken    string `json:"bearer_token" env:"TWITTER_ACCESS_TOKEN_SECRET"`
	RefreshToken   string `json:"refresh_token"`
}

type archive struct {
	api     *twitter.Client
	userID  string
	sinceId int64
	maxId   int64
	count   int64
	tweets  []*twitter.TweetObj
	media   []*twitter.MediaObj
}

func newArchive(api *twitter.Client) *archive {
	return &archive{
		api:     api,
		userID:  "3519312377",
		count:   2500,
		sinceId: int64(1529829284902227968),
		maxId:   -1,
	}
}

type authorize struct {
	Token string
}

func (a authorize) Add(req *http.Request) {
	req.Header.Add("Authorization", fmt.Sprintf("Bearer %s", a.Token))
}

func getBearerToken(c twitterAuthConfig) (string, error) {
	data := url.Values{}
	data.Set("grant_type", "refresh_token")
	data.Set("client_id", c.ClientID)
	data.Set("refresh_token", c.RefreshToken)

	req, err := http.NewRequest("POST", "https://api.twitter.com/2/oauth2/token", strings.NewReader(data.Encode()))
	if err != nil {
		return "", fmt.Errorf("cannot create /token request: %+v", err)
	}

	b64Token := base64.StdEncoding.EncodeToString(
		[]byte(fmt.Sprintf("%s:%s", c.ClientID, c.ClientSecret)))
	req.Header.Add("Authorization", "Basic "+b64Token)
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded;charset=UTF-8")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("/token request failed: %+v", err)
	}
	defer resp.Body.Close()

	var v struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		panic(err)
	}
	println(string(b))
	if err := json.Unmarshal(b, &v); err != nil {
		return "", fmt.Errorf("error parsing json in /token response: %+v", err)
	}
	if v.AccessToken == "" {
		return "", fmt.Errorf("/token response does not have access_token")
	}
	if v.RefreshToken == "" {
		return "", fmt.Errorf("/token response does not have refresh_token")
	}
	c.RefreshToken = v.RefreshToken
	c.BearerToken = v.AccessToken
	file, err := json.MarshalIndent(c, "", " ")
	if err != nil {
		panic(err)
	}
	err = ioutil.WriteFile(".taconfig", file, 0644)
	if err != nil {
		panic(err)
	}
	return v.AccessToken, nil
}

func (a *archive) fetchTweets() error {
	timeline, err := a.api.UserTweetTimeline(context.Background(), a.userID, a.timelineOpts())
	if err != nil {
		return err
	}
	results := timeline.Raw.Tweets
	if len(results) == 0 {
		fmt.Printf("No new tweets?")
		return nil
	}
	fmt.Printf("fetched %d tweets from twitter\n", len(results))
	a.tweets = append(a.tweets, timeline.Raw.Tweets...)
	a.media = append(a.media, timeline.Raw.Includes.Media...)
	return nil
}

// Params configures URL parameters for a request to the Twitter API.
func (a *archive) timelineOpts() twitter.UserTweetTimelineOpts {
	return twitter.UserTweetTimelineOpts{
		Excludes:    []twitter.Exclude{twitter.ExcludeReplies, twitter.ExcludeRetweets},
		TweetFields: []twitter.TweetField{twitter.TweetFieldCreatedAt, twitter.TweetFieldAuthorID, twitter.TweetFieldConversationID, twitter.TweetFieldPublicMetrics, twitter.TweetFieldContextAnnotations},
		UserFields:  []twitter.UserField{twitter.UserFieldUserName},
		Expansions:  []twitter.Expansion{twitter.ExpansionAuthorID, twitter.ExpansionAttachmentsMediaKeys},
		MediaFields: []twitter.MediaField{twitter.MediaFieldURL},
		MaxResults:  100,
		SinceID:     fmt.Sprintf("%d", a.sinceId),
	}
}

func newTwitterAPI() *twitter.Client {
	i := flag.String("c", ".taconfig", "Location of tua JSON configuration.")
	flag.Parse()

	var c twitterAuthConfig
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

	bearerToken, err := getBearerToken(c)
	if err != nil {
		panic(err)
	}

	api := &twitter.Client{
		Authorizer: authorize{
			Token: bearerToken,
		},
		Client: http.DefaultClient,
		Host:   "https://api.twitter.com",
	}
	return api
}

func tweetToURL(tweet *twitter.TweetObj) string {
	return fmt.Sprintf("https://twitter.com/dasharez0ne/status/%s", tweet.ID)
}
