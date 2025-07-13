package gosuapi

type User struct {
	ID            int    `json:"id"`
	Username      string `json:"username"`
	ProfileColour string `json:"profile_colour"`
	AvatarURL     string `json:"avatar_url"`
	CountryCode   string `json:"country_code"`
	IsActive      bool   `json:"is_active"`
	IsBot         bool   `json:"is_bot"`
	IsDeleted     bool   `json:"is_deleted"`
	IsOnline      bool   `json:"is_online"`
	IsSupporter   bool   `json:"is_supporter"`
}
