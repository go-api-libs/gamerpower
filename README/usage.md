To install the library, use the following command:

```shell
go get github.com/go-api-libs/gamerpower/pkg/gamerpower
```

### Example: List the Free Games

```go
package main

import (
	"context"
	"fmt"

	"github.com/go-api-libs/gamerpower/pkg/gamerpower"
)

func main() {
	c, err := gamerpower.NewClient()
	if err != nil {
		panic(err)
	}

	giveaways, err := c.ListGiveaways(context.Background())
	if err != nil {
		panic(err)
	}

	for _, g := range giveaways {
		if g.Type == "Game" {
			fmt.Printf("%s (%s), until %s: %s\n", g.Title, g.Platforms, g.EndDate, g.OpenGiveawayURL.String())
		}
	}
}
```

A giveaway's `Worth` and `EndDate` are text, "N/A" where there is none.

`GetWorth` tells how many giveaways there are and what they are worth together. For tests, package `gamerpowertest`
starts a server that answers as your test says, and a client that calls it.
