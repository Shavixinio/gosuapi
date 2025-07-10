package gosuapi

type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Country  struct {
		Code string `json:"code"`
	} `json:"country"`
	Statistics struct {
		PP float64 `json:"pp"`
	} `json:"statistics"`
}
