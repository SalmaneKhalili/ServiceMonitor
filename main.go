package main

import (
	"bufio"
	"fmt"
	"net/http"
	"os"
	"time"
)

func getUrls() ([]string, error) {
	fd, err := os.Open("urls.txt")
	if err != nil {
		return nil, err
	}
	defer fd.Close()

	urls := make([]string, 0)
	scanner := bufio.NewScanner(fd)
	for scanner.Scan() {
		urls = append(urls, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return urls, nil
}

func getResponses(requests []*http.Request) {
	client := &http.Client{}
	times := []time.Duration{}
	responses := []*http.Response{}
	for _, req := range requests {
		start := time.Now()
		res, err := client.Do(req)
		elapsed := time.Since(start)
		times = append(times, elapsed)
		if err != nil {
			continue
		}
		responses = append(responses, res)
	}
}

func getRequests(urls []string) ([]*http.Response, []time.Duration, error) {
	var responses []*http.Response
	var times []time.Duration
	for _, url := range urls {
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			fmt.Println("Failed to make new request: ", err, " Url: "+url)
			continue
		}

	}
	return responses, times, nil
}

func main() {
	urls, err := getUrls()
	if err != nil {
		fmt.Println("Failed to load URLS from file.")
		return
	}
	responses, times, err := getResponses(urls)
	if err != nil {
		fmt.Println("failed to fetch responses", err)
		return
	}

	for i, response := range responses {
		fmt.Printf("%s \n Status Code: %s Time: %v\n", urls[i], response.Status, times[i])
		response.Body.Close()
	}
}
