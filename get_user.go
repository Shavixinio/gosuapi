package gosuapi

import (
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"path"
)

type Request struct {
	Username string
	Ruleset  Ruleset
}

func (c *Client) GetUser(req Request) (*User, error) {
	u, err := url.Parse("https://osu.ppy.sh/api/v2/users/")
	if err != nil {
		log.Fatal(err)
	}

	if req.Ruleset != "" {
		u.Path = path.Join(u.Path, req.Username, string(req.Ruleset))
	} else {
		u.Path = path.Join(u.Path, req.Username)
	}

	s := u.String()

	resp, err := c.Get(s)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()

	var user User
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return nil, fmt.Errorf("failed to decode user JSON: %w", err)
	}

	return &user, nil
}
