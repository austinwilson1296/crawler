package main

import (
	
	"log"
	"strings"
	"net/url"
	"fmt"
	"github.com/PuerkitoBio/goquery"
)




func getH1FromHTML(html string) string{
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil{
		log.Fatal(err)
	}
	elem := doc.Find("h1")
	if elem.Length() == 0{
		return ""
	}else{
		return strings.TrimSpace(elem.Text())
	}
	
	
}

func getFirstParagraphFromHTML(html string) string{
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil{
		log.Fatal(err)
	}
	main := doc.Find("main") 
	if main.Length() <= 0 {
		return strings.TrimSpace(doc.Find("p").First().Text())
	} else{
		return strings.TrimSpace(main.Find("p").First().Text())
	}

	
	
}

func getURLsFromHTML(htmlBody string, baseURL *url.URL) ([]string, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlBody))
	if err != nil {
		return nil, fmt.Errorf("couldn't parse HTML: %w", err)
	}

	var urls []string
	doc.Find("a[href]").Each(func(_ int, s *goquery.Selection) {
		href, ok := s.Attr("href")
		if !ok {
			return
		}
		href = strings.TrimSpace(href)
		if href == "" {
			return
		}

		u, err := url.Parse(href)
		if err != nil {
			fmt.Printf("couldn't parse href %q: %v\n", href, err)
			return
		}

		resolved := baseURL.ResolveReference(u)
		urls = append(urls, resolved.String())
	})

	return urls, nil
}

func getImagesFromHTML(htmlBody string, baseURL *url.URL) ([]string, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlBody))
	if err != nil {
		return nil, fmt.Errorf("couldn't parse HTML: %w", err)
	}

	var imageURLs []string
	doc.Find("img").Each(func(_ int, s *goquery.Selection) {
		src, ok := s.Attr("src")
		if !ok || strings.TrimSpace(src) == "" {
			return
		}

		u, err := url.Parse(src)
		if err != nil {
			fmt.Printf("couldn't parse src %q: %v\n", src, err)
			return
		}

		absolute := baseURL.ResolveReference(u)
		imageURLs = append(imageURLs, absolute.String())
	})

	return imageURLs, nil
}