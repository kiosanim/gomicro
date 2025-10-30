package client

import (
	"context"
	"encoding/json"
	"github.com/kiosanim/gomicro/types"
	"net/http"
)

type Client struct {
	endpoint string
}

func NewClient(endpoint string) *Client {
	return &Client{
		endpoint: endpoint,
	}
}

func (c *Client) GetPerson(ctx context.Context) (person *types.Person, err error) {
	req, err := http.NewRequest(http.MethodGet, c.endpoint, nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	person = &types.Person{}
	err = json.NewDecoder(resp.Body).Decode(person)
	if err != nil {
		return nil, err
	}
	return person, nil
}
