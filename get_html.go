package main

import (
	"io"
	"net/http"
	"strings"
	"fmt"
)

func getHTML(rawURL string) (string, error) {
    req, err := http.NewRequest("GET", rawURL, nil)
    if err != nil {
        return "", fmt.Errorf("error generating request: %w", err)
    }
    req.Header.Set("User-Agent", "BootCrawler/1.0")

    client := &http.Client{}
    
    response, err := client.Do(req)
    if err != nil {
        return "", fmt.Errorf("error sending request: %w", err)
    }
    defer response.Body.Close()

    
    if response.StatusCode > 399 {
        return "", fmt.Errorf("status code is >= 400: %d", response.StatusCode)
    }

    
    contentType := response.Header.Get("Content-Type")
    if !strings.Contains(contentType, "text/html") {
        return "", fmt.Errorf("content type is not HTML: %s", contentType)
    }

    data, err := io.ReadAll(response.Body)
    if err != nil {
        return "", fmt.Errorf("unable to read response: %w", err)
    }
    
    return string(data), nil
}