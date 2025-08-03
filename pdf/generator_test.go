package pdf

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalStorageGenerator_Generate(t *testing.T) {
	generator := newLocalStorageGenerator()
	ctx := context.Background()

	// Test content
	content := "Hello World!\nThis is a test PDF generation.\nMultiple lines should be handled properly."
	req := RenderPDFRequest{
		Content:  content,
		Filename: "test_basic.pdf",
	}

	// Execute
	response, err := generator.Generate(ctx, req)

	// Assert
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if response.URL == "" {
		t.Error("Expected non-empty URL")
	}
	fmt.Printf("Generated PDF URL for %s: %s\n", req.Filename, response.URL)

	// Verify the file exists
	if _, err := os.Stat(response.URL); os.IsNotExist(err) {
		t.Errorf("Expected file to exist at path: %s", response.URL)
	}

	// Verify the file is in the correct directory
	expectedDir := localStoragePath
	actualDir := filepath.Dir(response.URL)
	if !strings.HasSuffix(actualDir, expectedDir) {
		t.Errorf("Expected file to be in directory ending with %s, got: %s", expectedDir, actualDir)
	}

	// Verify the file has PDF extension
	if filepath.Ext(response.URL) != ".pdf" {
		t.Errorf("Expected PDF file extension, got: %s", filepath.Ext(response.URL))
	}

	// Verify file has non-zero size
	fileInfo, err := os.Stat(response.URL)
	if err != nil {
		t.Fatalf("Failed to get file stats: %v", err)
	}

	if fileInfo.Size() == 0 {
		t.Error("Expected non-empty PDF file")
	}
}

func TestLocalStorageGenerator_Generate_EmptyContent(t *testing.T) {
	generator := newLocalStorageGenerator()
	ctx := context.Background()

	// Execute with empty content
	req := RenderPDFRequest{
		Content:  "",
		Filename: "test_empty.pdf",
	}
	response, err := generator.Generate(ctx, req)

	// Assert
	if err != nil {
		t.Fatalf("Expected no error with empty content, got: %v", err)
	}

	if response.URL == "" {
		t.Error("Expected non-empty URL even with empty content")
	}

	// Verify the file exists
	if _, err := os.Stat(response.URL); os.IsNotExist(err) {
		t.Errorf("Expected file to exist at path: %s", response.URL)
	}
}

func TestLocalStorageGenerator_Generate_LongContent(t *testing.T) {
	generator := newLocalStorageGenerator()
	ctx := context.Background()

	// Create long content that will span multiple pages
	var contentBuilder strings.Builder
	for i := 0; i < 100; i++ {
		contentBuilder.WriteString("This is line ")
		contentBuilder.WriteString(strings.Repeat(string(rune('0'+i%10)), 10))
		contentBuilder.WriteString(" with some long text that should test word wrapping functionality in the PDF generator. ")
		contentBuilder.WriteString("This line contains enough text to potentially exceed the page width and should be wrapped properly.\n")
	}
	longContent := contentBuilder.String()

	// Execute
	req := RenderPDFRequest{
		Content:  longContent,
		Filename: "test_long.pdf",
	}
	response, err := generator.Generate(ctx, req)

	// Assert
	if err != nil {
		t.Fatalf("Expected no error with long content, got: %v", err)
	}

	if response.URL == "" {
		t.Error("Expected non-empty URL")
	}

	// Verify the file exists and has reasonable size
	fileInfo, err := os.Stat(response.URL)
	if err != nil {
		t.Fatalf("Failed to get file stats: %v", err)
	}

	if fileInfo.Size() < 1000 { // Expect at least 1KB for this much content
		t.Errorf("Expected larger PDF file for long content, got %d bytes", fileInfo.Size())
	}
}

func TestLocalStorageGenerator_Generate_SpecialCharacters(t *testing.T) {
	generator := newLocalStorageGenerator()
	ctx := context.Background()

	// Test content with special characters
	content := "Special Characters Test:\n• Bullet points\n→ Arrows\n© Copyright symbols\n® Registered marks\n™ Trademarks\n" +
		"Unicode: α β γ δ ε\n" +
		"Numbers: 1234567890\n" +
		"Symbols: !@#$%^&*()\n" +
		"Quotes: \"Hello\" 'World'"

	// Execute
	req := RenderPDFRequest{
		Content:  content,
		Filename: "test_special_chars.pdf",
	}
	response, err := generator.Generate(ctx, req)

	// Assert
	if err != nil {
		t.Fatalf("Expected no error with special characters, got: %v", err)
	}

	if response.URL == "" {
		t.Error("Expected non-empty URL")
	}

	// Verify the file exists
	if _, err := os.Stat(response.URL); os.IsNotExist(err) {
		t.Errorf("Expected file to exist at path: %s", response.URL)
	}
}

func TestLocalStorageGenerator_UniqueFilenames(t *testing.T) {
	generator := newLocalStorageGenerator()
	ctx := context.Background()
	content := "Testing unique filenames"

	// Generate multiple PDFs quickly
	var paths []string
	filenames := []string{"test_unique_1.pdf", "test_unique_2.pdf", "test_unique_3.pdf"}
	for i := 0; i < 3; i++ {
		req := RenderPDFRequest{
			Content:  content,
			Filename: filenames[i],
		}
		response, err := generator.Generate(ctx, req)
		if err != nil {
			t.Fatalf("Expected no error for generation %d, got: %v", i, err)
		}
		paths = append(paths, response.URL)
	}

	// Verify all paths are different
	for i := 0; i < len(paths); i++ {
		for j := i + 1; j < len(paths); j++ {
			if paths[i] == paths[j] {
				t.Errorf("Expected unique filenames, but got duplicate: %s", paths[i])
			}
		}
	}

	// Verify all files exist
	for _, path := range paths {
		if _, err := os.Stat(path); os.IsNotExist(err) {
			t.Errorf("Expected file to exist at path: %s", path)
		}
	}
}

func TestGetGenerator(t *testing.T) {
	generator := GetGenerator()

	if generator == nil {
		t.Error("Expected non-nil generator")
	}

	// Test that it returns a working generator
	ctx := context.Background()
	req := RenderPDFRequest{
		Content:  "Testing GetGenerator function",
		Filename: "test_get_generator.pdf",
	}
	response, err := generator.Generate(ctx, req)

	if err != nil {
		t.Fatalf("Expected no error from GetGenerator().Generate(), got: %v", err)
	}

	if response.URL == "" {
		t.Error("Expected non-empty path from GetGenerator().Generate()")
	}
}
