// A stand-in ContextY'all server for smoke.sh, which copies it into the
// module to build it. It prints its address, then serves until it's stopped.
package main

import (
	"fmt"
	"os"

	"github.com/ContextYall/cyall/internal/fakeserver"
)

func main() {
	srv := fakeserver.New(map[string]fakeserver.Key{
		os.Getenv("SMOKE_KEY"): {Project: "smoke", Kind: "agent", Scopes: []string{"entries:read", "entries:write"}},
	})
	fmt.Println(srv.URL)
	select {}
}
