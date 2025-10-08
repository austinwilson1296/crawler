package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"
)

func writeCSVRport(pages map[string]PageData, filename string) error{
	file,err := os.Create(filename)
	if err != nil{
		fmt.Errorf("unable to create file: %s",err)
	}
	defer file.Close()
	writer := csv.NewWriter(file)
	header := []string{"page_url","h1","first_paragraph","outgoing_link_urls","image_urls"}
	writer.Write(header)
	for _,page := range pages{
		writer.Write([]string{
			page.URL,
			page.H1,
			page.FirstParagraph,
			strings.Join(page.OutgoingLinks,";"),
			strings.Join(page.ImageURLs,";")})
	}
	

	return nil
}