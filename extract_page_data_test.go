package main

import(
	"testing"
	"reflect"
)

func TestExtractPageData(t *testing.T) {
	inputURL := "https://blog.boot.dev"
	inputBody := `<html><body>
        <h1>Test Title</h1>
        <p>This is the first paragraph.</p>
        <a href="/link1">Link 1</a>
        <img src="/image1.jpg" alt="Image 1">
    </body></html>`

	actual := extractPageData(inputBody, inputURL)

	expected := PageData{
		URL:             "https://blog.boot.dev",
		H1:              "Test Title",
		FirstParagraph: "This is the first paragraph.",
		OutgoingLinks:  []string{"https://blog.boot.dev/link1"},
		ImageURLs:      []string{"https://blog.boot.dev/image1.jpg"},
	}

	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %+v, got %+v", expected, actual)
	}
}

func TestExtractPageData_MixedLinksAndImages(t *testing.T) {
	inputURL := "https://example.com/blog"
	inputBody := `<html><body>
        <h1>Go Testing Example</h1>
        <p>Learning how to write tests in Go.</p>
        <a href="/post1">Post 1</a>
        <a href="https://external.com/post2">External Post</a>
        <img src="/img/post1.jpg" alt="Post 1 Image">
        <img src="https://cdn.example.com/img/post2.jpg" alt="Post 2 Image">
    </body></html>`

	actual := extractPageData(inputBody, inputURL)

	expected := PageData{
		URL:             "https://example.com/blog",
		H1:              "Go Testing Example",
		FirstParagraph:  "Learning how to write tests in Go.",
		OutgoingLinks:   []string{"https://example.com/post1", "https://external.com/post2"},
		ImageURLs:       []string{"https://example.com/img/post1.jpg", "https://cdn.example.com/img/post2.jpg"},
	}

	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %+v, got %+v", expected, actual)
	}
}

func TestExtractPageData_noH1(t *testing.T) {
	inputURL := "https://example.com/blog"
	inputBody := `<html><body>
        
        <p>Learning how to write tests in Go.</p>
        <a href="/post1">Post 1</a>
        <a href="https://external.com/post2">External Post</a>
        <img src="/img/post1.jpg" alt="Post 1 Image">
        <img src="https://cdn.example.com/img/post2.jpg" alt="Post 2 Image">
    </body></html>`

	actual := extractPageData(inputBody, inputURL)

	expected := PageData{
		URL:             "https://example.com/blog",
		H1:              "",
		FirstParagraph:  "Learning how to write tests in Go.",
		OutgoingLinks:   []string{"https://example.com/post1", "https://external.com/post2"},
		ImageURLs:       []string{"https://example.com/img/post1.jpg", "https://cdn.example.com/img/post2.jpg"},
	}

	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %+v, got %+v", expected, actual)
	}
}

