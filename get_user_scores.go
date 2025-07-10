package gosuapi

import (
	"encoding/json"
	"fmt"
)

func (c *Client) GetUserScores(userID int64, scoreType string, opts *UserScoresOptions) ([]Score, error) {
	url := fmt.Sprintf("https://osu.ppy.sh/api/v2/users/%d/scores/%s", userID, scoreType)

	if opts != nil {
		query := opts.toQuery()
		if query != "" {
			url += "?" + query
		}
	}
	resp, err := c.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to get response: %w", err)
	}
	defer resp.Body.Close()

	var userScores []Score
	if err := json.NewDecoder(resp.Body).Decode(&userScores); err != nil {
		return nil, fmt.Errorf("failed to decode user scores: %s", err)
	}
	return userScores, nil
}
