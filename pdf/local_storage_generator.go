package pdf

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/google/uuid"
	"github.com/jung-kurt/gofpdf"
)

const (
	localStoragePath = "generated-pdfs"
)

var (
	generatorMutex sync.Mutex
)

type localStorageGenerator struct{}

func newLocalStorageGenerator() *localStorageGenerator {
	return &localStorageGenerator{}
}

func (g *localStorageGenerator) Generate(ctx context.Context, req RenderPDFRequest) (res RenderPDFResponse, err error) {
	generatorMutex.Lock()
	defer generatorMutex.Unlock()

	// Create the directory if it doesn't exist
	err = os.MkdirAll(localStoragePath, 0755)
	if err != nil {
		return RenderPDFResponse{}, fmt.Errorf("failed to create directory: %w", err)
	}
	filename := req.Filename
	if filename == "" {
		filename = uuid.NewString() + ".pdf"
	}
	filePath := filepath.Join(localStoragePath, filename)

	// Create a new PDF document
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()

	// Set font
	pdf.SetFont("Arial", "", 12)

	// Split content into lines and add to PDF
	lines := strings.Split(req.Content, "\n")
	currentY := 20.0
	lineHeight := 6.0
	leftMargin := 20.0
	pageWidth := 210.0  // A4 width in mm
	pageHeight := 297.0 // A4 height in mm
	rightMargin := 20.0
	bottomMargin := 20.0
	textWidth := pageWidth - leftMargin - rightMargin

	for _, line := range lines {
		// Check if we need a new page
		if currentY > pageHeight-bottomMargin {
			pdf.AddPage()
			currentY = 20.0
		}

		// Handle long lines by wrapping them
		if pdf.GetStringWidth(line) > textWidth {
			// Split long lines into multiple lines
			words := strings.Fields(line)
			currentLine := ""

			for _, word := range words {
				testLine := currentLine
				if testLine != "" {
					testLine += " "
				}
				testLine += word

				if pdf.GetStringWidth(testLine) > textWidth {
					if currentLine != "" {
						// Print the current line and start a new one
						pdf.SetXY(leftMargin, currentY)
						pdf.Cell(textWidth, lineHeight, currentLine)
						currentY += lineHeight

						// Check if we need a new page
						if currentY > pageHeight-bottomMargin {
							pdf.AddPage()
							currentY = 20.0
						}
					}
					currentLine = word
				} else {
					currentLine = testLine
				}
			}

			// Print the remaining text
			if currentLine != "" {
				pdf.SetXY(leftMargin, currentY)
				pdf.Cell(textWidth, lineHeight, currentLine)
				currentY += lineHeight
			}
		} else {
			// Line fits, print it directly
			pdf.SetXY(leftMargin, currentY)
			pdf.Cell(textWidth, lineHeight, line)
			currentY += lineHeight
		}
	}

	// Save the PDF file
	err = pdf.OutputFileAndClose(filePath)
	if err != nil {
		return RenderPDFResponse{}, fmt.Errorf("failed to save PDF: %w", err)
	}

	// Get absolute path
	res.URL, err = filepath.Abs(filePath)
	if err != nil {
		return RenderPDFResponse{}, fmt.Errorf("failed to get absolute path: %w", err)
	}

	return
}
