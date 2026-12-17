package client

import (
	"io"
	"net/http"
)

type RAGClient struct {
	BaseURL string
}

func New(baseURL string) *RAGClient {
	return &RAGClient{
		BaseURL: baseURL,
	}
}

func (c *RAGClient) Health() ([]byte, error) {
	resp, err := http.Get(c.BaseURL + "/healthz")
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	return io.ReadAll(resp.Body)
}
