package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/g8rswimmer/go-twitter/v2"
)

func (a *archive) imageAlreadyMirrored(tweet *twitter.TweetObj) bool {
	f := a.getImageFilename(tweet)
	return fileExists(f)
}

func (a *archive) mirrorImage(tweet *twitter.TweetObj) {
	url := a.getBigImageUrl(tweet)
	f := a.getImageFilename(tweet)
	err := DownloadFile(f, url)
	if err != nil {
		fmt.Print("?")
	}
	fmt.Print("D")
}

func (a *archive) getImageFilename(tweet *twitter.TweetObj) string {
	url := a.getBigImageUrl(tweet)
	return imageUrlToFilename(url)
}

func imageUrlToFilename(url string) string {
	urlParts := strings.Split(url, "?")
	b := filepath.Base(urlParts[0])
	return "images/" + b + ".jpg"
}

func (a *archive) mirrorImages() error {
	fmt.Println("Mirroring images...")
	for _, tweet := range a.tweets {
		if isIgnored(tweet) {
			fmt.Print(".")
			continue
		}

		if a.imageAlreadyMirrored(tweet) {
			fmt.Print(".")
			continue
		}

		a.mirrorImage(tweet)
	}
	fmt.Println("   Done.")
	return nil
}

func DownloadFile(filepath string, url string) error {
	// Get the data
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// Create the file
	out, err := os.Create(filepath)
	if err != nil {
		return err
	}
	defer out.Close()

	// Write the body to file
	_, err = io.Copy(out, resp.Body)
	return err
}
