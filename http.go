package aziapi

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

func newBearerHttpClient(bearerToken string) bearerHttpClient {
	return bearerHttpClient{
		client:      &http.Client{Timeout: 5 * time.Second},
		bearerToken: bearerToken,
	}
}

type bearerHttpClient struct {
	client      *http.Client
	bearerToken string
}

func (c *bearerHttpClient) do(req *http.Request) (*http.Response, error) {
	return c.client.Do(req)
}

func (c *bearerHttpClient) addAuth(req *http.Request) {
	req.Header.Add("Authorization", "Bearer "+c.bearerToken)
}

func (c *bearerHttpClient) newRequest(method string, url string, body io.Reader) (*http.Request, error) {
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return nil, err
	}
	c.addAuth(req)
	return req, nil
}

func (c *bearerHttpClient) Get(url string, body io.Reader) (*[]byte, error) {
	req, err := c.newRequest(http.MethodGet, url, body)
	if err != nil {
		return nil, err
	}

	res, err := c.do(req)
	if err != nil {
		return nil, err
	}

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status code is not ok (code:%d)", res.StatusCode)
	}

	defer res.Body.Close()

	b, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	return &b, nil
}

func (c *bearerHttpClient) SetBearerToken(newToken string) {
	c.bearerToken = newToken
}
