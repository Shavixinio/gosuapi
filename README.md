# gosuapi

gosuapi is an API wrapper for [osu!api v2](https://osu.ppy.sh/docs/index.html#introduction) written in Go.

> [!WARNING]
> The project is a WIP and in very early stages of development, as I am making this project and at the same time just started learning Go. Most of the stuff here is probably subject to change

## Features (so far)
- API v2 support (no legacy API support)
- Getting info about an user and their scores

## Example usage

```go
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/Shavixinio/gosuapi"
)

func main() {
	client, err := gosuapi.InitClient("CLIENT_ID", "CLIENT_SECRET")
	if err != nil {
		panic(err)
	}

	myRequest := gosuapi.Request{
		Username: "Shavix",
		Ruleset:  gosuapi.Taiko,
	}

	resp, err := client.GetUser(myRequest)
	if err != nil {
		log.Fatalf("Error getting user: %v", err)
	}
	fmt.Println(resp)
}

```

## Contributing
I welcome all sorts of contributions. Feel free to make a pull request for any additions or changes you'd like to propose