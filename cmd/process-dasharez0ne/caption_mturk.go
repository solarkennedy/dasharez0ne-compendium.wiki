package main

import (
	"bufio"
	"bytes"
	"encoding/xml"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/mturk"
	"golang.org/x/net/html/charset"
)

const (
	// Sandbox
	//	HITTypeIdDashareZoneCaption = "3XCYFDC5RK64U7ISQOM2J62R5O97OB"
	//	HITLayoutDashareZoneCaption = "3VCWISQFEMOUUA7JSSN882M6W7WLLN"
	// MturkEndpoint = "https://mturk-requester-sandbox.us-east-1.amazonaws.com"
	// Prod
	HITTypeIdDashareZoneCaption = "3I6QNRBGCVKW5DMR1S6WE6VYZHAJCW"
	HITLayoutDashareZoneCaption = "31048Y3QPN8QFJZ62ITAN1G72EY7XD"
	MturkEndpoint               = ""
)

type questionFormAnswers struct {
	Answer []struct {
		QuestionIdentifier string
		FreeText           string
	}
}

func (a *Archive) uploadMtrukCaptionJobs() error {
	// Initialize a session in us-east-1 that the SDK will use to load
	// credentials from shared credentials file ~/.aws/credentials.
	os.Setenv("AWS_PROFILE", "mturk")
	sess, _ := session.NewSession(&aws.Config{
		Region:   aws.String("us-east-1"),
		Endpoint: aws.String(MturkEndpoint),
	}) // Create MTurk client
	svc := mturk.New(sess)
	resp, err := svc.GetAccountBalance(nil)
	if err != nil {
		fmt.Println("Got error calling GetAccountBalance:")
		fmt.Print(err.Error())
		os.Exit(1)
	}
	fmt.Print("Your available balance is: $")
	fmt.Println(*resp.AvailableBalance)

	postNewCaptionHITS(svc)
	return nil
}

func (a *Archive) processMturkCaptionJobs() error {
	os.Setenv("AWS_PROFILE", "mturk")
	sess, _ := session.NewSession(&aws.Config{
		Region:   aws.String("us-east-1"),
		Endpoint: aws.String(MturkEndpoint),
	})
	svc := mturk.New(sess)
	qAnswers := getCaptionResults(svc)
	fmt.Printf("%d raw results available from mturk\n", len(qAnswers))
	if len(qAnswers) == 0 {
		return nil
	}
	entries := loadWikiEntries()
	for imageFilename, answers := range qAnswers {
		processAnswers(imageFilename, answers, entries)
	}
	return nil
}

func processAnswers(imageFilename string, answers questionFormAnswers, entries []WikiEntry) {
	for _, e := range entries {
		entryFilename := imageUrlToFilename(e["image"].(string))
		if imageFilename == entryFilename {
			tags := getTagsFromAnswers(answers)
			e["tags"] = tags
			e["caption"] = getCaptionFromAnswers(answers)
			e.writeMD()
		}
	}
}

func getTagsFromAnswers(answers questionFormAnswers) []string {
	tags := []string{}
	for _, answer := range answers.Answer {
		if answer.QuestionIdentifier == "live.on" && answer.FreeText == "true" {
			tags = append(tags, "live")
		}
		if answer.QuestionIdentifier == "merch.on" && answer.FreeText == "true" {
			tags = append(tags, "merch")
		}
		if answer.QuestionIdentifier == "news.on" && answer.FreeText == "true" {
			tags = append(tags, "news")
		}
		if answer.QuestionIdentifier == "retweet.on" && answer.FreeText == "true" {
			tags = append(tags, "retweet")
		}
		if answer.QuestionIdentifier == "tag1" && answer.FreeText != "" {
			tags = append(tags, answer.FreeText)
		}
		if answer.QuestionIdentifier == "tag2" && answer.FreeText != "" {
			tags = append(tags, answer.FreeText)
		}
		if answer.QuestionIdentifier == "tag3" && answer.FreeText != "" {
			tags = append(tags, answer.FreeText)
		}
	}
	return tags
}

func getCaptionFromAnswers(answers questionFormAnswers) string {
	for _, answer := range answers.Answer {
		if answer.QuestionIdentifier == "caption" {
			return strings.ReplaceAll(answer.FreeText, "\r", "\n")
		}
	}
	return "No caption found in mturn answer??"
}

func getExistingHITAnnotations(svc *mturk.MTurk) ([]string, error) {
	annotations := []string{}
	hits, err := svc.ListReviewableHITs(&mturk.ListReviewableHITsInput{
		HITTypeId: aws.String(HITTypeIdDashareZoneCaption),
	})
	if err != nil {
		return annotations, err
	}
	for _, hit := range hits.HITs {
		annotation := ""
		if hit.RequesterAnnotation != nil {
			annotation = *hit.RequesterAnnotation
		}
		annotations = append(annotations, annotation)
	}
	return annotations, nil
}

func postNewCaptionHITS(svc *mturk.MTurk) {
	entries := loadWikiEntries()
	existingHITAnnotations, err := getExistingHITAnnotations(svc)
	if err != nil {
		fmt.Printf("Error getting existing hits to check before posting: %s\n", err)
		return
	}

	counter := 0
	for _, entry := range entries {
		if needsCaptioning(entry) {
			image := entry["image"].(string)
			annotation := imageUrlToFilename(image)
			if stringInSlice(annotation, existingHITAnnotations) {
				continue
			}
			url := postHIT(svc, image)
			if url != "" {
				fmt.Println(url)
				counter++
			}
		}
	}
	fmt.Printf("Posted %d HITs for captions\n", counter)
}

func postHIT(svc *mturk.MTurk, imageUrl string) string {
	chResp, chErr := svc.CreateHITWithHITType(&mturk.CreateHITWithHITTypeInput{
		HITTypeId:   aws.String(HITTypeIdDashareZoneCaption),
		HITLayoutId: aws.String(HITLayoutDashareZoneCaption),
		HITLayoutParameters: []*mturk.HITLayoutParameter{
			{
				Name:  aws.String("image_url"),
				Value: aws.String(imageUrl),
			},
		},
		LifetimeInSeconds:   aws.Int64(int64((time.Hour * 72).Seconds())),
		UniqueRequestToken:  aws.String(imageUrlToFilename(imageUrl)),
		RequesterAnnotation: aws.String(imageUrlToFilename(imageUrl)),
	})
	if chErr != nil {
		if strings.Contains(chErr.Error(), "already exists") {
			return ""
		}
		fmt.Println("Got error calling CreateHIT:")
		fmt.Println(chErr.Error())
		return ""
	}
	return fmt.Sprintf("https://worker.mturk.com/projects/%s/tasks\n", *chResp.HIT.HITTypeId)
}

func getCaptionResults(svc *mturk.MTurk) map[string]questionFormAnswers {
	hits, err := svc.ListReviewableHITs(&mturk.ListReviewableHITsInput{
		HITTypeId: aws.String(HITTypeIdDashareZoneCaption),
	})
	if err != nil {
		fmt.Print(err)
		return nil
	}
	fmt.Printf("Reviewing %d finished HITS\n", len(hits.HITs))
	qAnswers := map[string]questionFormAnswers{}
	for _, hit := range hits.HITs {
		if hit.RequesterAnnotation == nil {
			continue
		}
		qAnswer := processFinishedHIT(svc, hit)
		qAnswers[*hit.RequesterAnnotation] = qAnswer
	}
	return qAnswers
}

func processFinishedHIT(svc *mturk.MTurk, hit *mturk.HIT) questionFormAnswers {
	assignment, err := svc.ListAssignmentsForHIT(&mturk.ListAssignmentsForHITInput{
		HITId: hit.HITId,
	})
	if err != nil {
		fmt.Print(err)
		return questionFormAnswers{}
	}
	if len(assignment.Assignments) == 0 {
		fmt.Printf("No assignments in HIT?")
		return questionFormAnswers{}
	}
	a := assignment.Assignments[len(assignment.Assignments)-1]
	return processFinishedHITAnswer(*a.Answer)
}

func processFinishedHITAnswer(answer string) questionFormAnswers {
	var q questionFormAnswers
	b := bytes.NewBufferString(answer)
	decoder := xml.NewDecoder(bufio.NewReader(b))
	decoder.CharsetReader = charset.NewReaderLabel
	err := decoder.Decode(&q)
	if err != nil {
		log.Println(err)
	}
	return q
}

func stringInSlice(a string, list []string) bool {
	for _, b := range list {
		if b == a {
			return true
		}
	}
	return false
}
