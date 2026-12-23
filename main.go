package main

import (
	"bufio"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"time"
)

//
// func getUrls() ([]string, error) {
// 	fd, err := os.Open("urls.txt")
// 	if err != nil {
// 		return nil, err
// 	}
// 	defer fd.Close()
//
// 	urls := make([]string, 0)
// 	scanner := bufio.NewScanner(fd)
// 	for scanner.Scan() {
// 		urls = append(urls, scanner.Text())
// 	}
// 	if err := scanner.Err(); err != nil {
// 		return nil, err
// 	}
//
// 	return urls, nil
// }

//
// func getResponses(requests []*http.Request) ([]*http.Response, []time.Duration) {
// 	client := &http.Client{}
// 	times := []time.Duration{}
// 	responses := []*http.Response{}
// 	for _, req := range requests {
// 		start := time.Now()
// 		res, err := client.Do(req)
// 		elapsed := time.Since(start)
// 		times = append(times, elapsed)
// 		if err != nil {
// 			continue
// 		}
// 		responses = append(responses, res)
// 	}
// 	return responses, times
// }

type Result struct {
	URL        string
	StatusCode string
	Duration   time.Duration
	Err        error
}

func newResults() ([]*Result, error) {
	fd, err := os.Open("urls.txt")
	if err != nil {
		return nil, err
	}
	defer fd.Close()

	Results := make([]*Result, 0)
	scanner := bufio.NewScanner(fd)
	for scanner.Scan() {
		result := Result{URL: scanner.Text()}
		Results = append(Results, &result)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return Results, nil
}

func validateURL(s string) error {
	parsed, err := url.Parse(s)
	if err != nil {
		return err
	}

	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("unsupported URL scheme: %q", parsed.Scheme)
	}

	if parsed.Hostname() == "" {
		return fmt.Errorf("missing hostname")
	}

	return nil
}

func getResponses(results []*Result) {
	client := &http.Client{Timeout: 5 * time.Second}
	for i := range results {
		err := validateURL(results[i].URL)
		if err == nil {
			req, err := http.NewRequest("GET", results[i].URL, nil)
			if err != nil {
				results[i].Err = fmt.Errorf("Failed to create request: %w", err)
				continue
			}
			start := time.Now()
			response, err := client.Do(req)
			elapsed := time.Since(start)
			results[i].Duration = elapsed

			if err != nil {
				results[i].Err = fmt.Errorf("Client failed to send request: %w", err)
				continue
			}
			results[i].StatusCode = response.Status
			response.Body.Close()

		} else {
			results[i].Err = err
		}

	}
}

func main() {
	results, err := newResults()
	if err != nil {
		fmt.Println("Failed to load URLS from file: ", err)
		return
	}
	getResponses(results)
	for i := range results {
		fmt.Println("----Request----")
		if results[i].Err == nil {
			fmt.Println("URL: ", results[i].URL)
			fmt.Println("Status Code: ", results[i].StatusCode)
			fmt.Println("Duration: ", results[i].Duration)
		} else {
			fmt.Println("URL: ", results[i].URL)
			fmt.Println("Status Code: ", results[i].StatusCode)
			fmt.Println("Duration: ", results[i].Duration)
			fmt.Println("Error: ", results[i].Err)
		}
	}
}
