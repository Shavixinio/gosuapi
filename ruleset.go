package gosuapi

type Ruleset int

const (
	Osu Ruleset = iota
	Taiko
	Fruits
	Mania
)

var rulesetNames = map[Ruleset]string{
	Osu:    "osu!", // As in osu!standard
	Taiko:  "Taiko",
	Fruits: "Fruits",
	Mania:  "Mania",
}

// TODO: Something about this being unused?
