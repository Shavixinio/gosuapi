package gosuapi

import (
	"encoding/json"
	"fmt"
)

func (c *Client) GetUser(username string, ruleset Ruleset) (*User, error) {
	url := fmt.Sprintf("https://osu.ppy.sh/api/v2/users/%s/%s", username, ruleset)

	resp, err := c.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to GET user: %w", err)
	}
	defer resp.Body.Close()

	var user User
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return nil, fmt.Errorf("failed to decode user JSON: %w", err)
	}

	return &user, nil
}
