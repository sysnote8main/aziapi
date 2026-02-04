package aziapi

import (
	"encoding/json"
	"strings"
)

const (
	DEFAULT_ENDPOINT string = "https://api-ktor.azisaba.net"
)

type AziApiClient struct {
	httpClient *bearerHttpClient
	baseUrl    string
}

func NewAziApiClient(token string) AziApiClient {
	return NewAziApiClientWithEndpoint(token, DEFAULT_ENDPOINT)
}

func NewAziApiClientWithEndpoint(token string, baseUrl string) AziApiClient {
	httpClient := newBearerHttpClient(token)
	return AziApiClient{
		httpClient: &httpClient,
		baseUrl:    strings.TrimRight(baseUrl, "/"),
	}
}

func (c *AziApiClient) getUrl(subPath string) string {
	return c.baseUrl + subPath
}

func (c *AziApiClient) GetCounts() (*CountsResponse, error) {
	b, err := c.httpClient.Get(c.getUrl("/counts"), nil)
	if err != nil {
		return nil, err
	}
	var data CountsResponse
	if err = json.Unmarshal(*b, &data); err != nil {
		return nil, err
	}
	return &data, nil
}
