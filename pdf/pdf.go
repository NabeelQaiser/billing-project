package pdf

import (
	"context"

	"encore.dev/beta/errs"
)

type RenderPDFRequest struct {
	Content  string `json:"content"`
	Filename string `json:"filename"`
}

type RenderPDFResponse struct {
	URL string `json:"url"`
}

// RenderPDF renders a PDF from the provided content and returns a URL to the rendered PDF.
//
//encore:api public method=POST path=/pdf/render
func RenderPDF(ctx context.Context, req RenderPDFRequest) (res RenderPDFResponse, err error) {
	res, err = GetGenerator().Generate(ctx, req)
	if err != nil {
		err = &errs.Error{
			Code:    errs.Internal,
			Message: err.Error(),
		}
	}

	return
}
