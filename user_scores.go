package gosuapi

import (
	"fmt"
	"net/url"
)

type UserScoresOptions struct {
	Mode       string
	Limit      int
	Offset     int
	LegacyOnly bool
	Mods       string
}

func (opt *UserScoresOptions) toQuery() string {
	values := url.Values{}
	if opt.Mode != "" {
		values.Set("mode", opt.Mode)
	}
	if opt.Limit > 0 {
		values.Set("limit", fmt.Sprint(opt.Limit))
	}
	if opt.Offset > 0 {
		values.Set("offset", fmt.Sprint(opt.Offset))
	}
	if opt.LegacyOnly {
		values.Set("legacy_only", "true")
	}
	if opt.Mods != "" {
		values.Set("mods", opt.Mods)
	}
	return values.Encode()
}
