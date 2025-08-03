package pdf

import "context"

type Generator interface {
	Generate(ctx context.Context, req RenderPDFRequest) (RenderPDFResponse, error)
}

func GetGenerator() Generator {
	return newLocalStorageGenerator()
}
