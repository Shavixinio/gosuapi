package gosuapi

type Score struct {
	ID     int64   `json:"id"`
	PP     float64 `json:"pp"`
	Rank   string  `json:"rank"`
	Score  int64   `json:"score"`
	Mode   string  `json:"mode"`
	Passed bool    `json:"passed"`
}
