package gosuapi

import (
	"context"
	"net/http"

	"golang.org/x/oauth2/clientcredentials"
)

type Client struct {
	httpClient *http.Client
}

func InitClient(clientID, clientSecret string) (*Client, error) {
	config := clientcredentials.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		TokenURL:     "https://osu.ppy.sh/oauth/token",
		Scopes:       []string{"public"},
	}

	ctx := context.Background()
	httpClient := config.Client(ctx)

	return &Client{
		httpClient: httpClient,
	}, nil
}

func (c *Client) Get(url string) (*http.Response, error) {
	return c.httpClient.Get(url)
}
