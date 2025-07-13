package gosuapi

type Beatmap struct {
	BeatmapsetId     int     `json:"beatmapset_id"`
	DifficultyRating float64 `json:"difficulty_rating"`
	ID               int     `json:"id"`
	Mode             Ruleset `json:"mode"`
	Status           string  `json:"status"`
}
