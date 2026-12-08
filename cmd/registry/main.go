// Command registry runs a registry that mounts EVERY plain-HTTP tree this
// library can serve. It is the one binary that is NOT a single protocol: it
// exists for local/dev use and as a smoke test of httpcache.Trees. In
// production each tree ships as its own tiny plugin repo
// (easy-registry-cran, easy-registry-hackage, ...) that calls
// httpcache.Register("<tree>") for exactly one protocol.
package main

import (
	"flag"
	"log"
	"os"
	"time"

	hcache "github.com/easydev-org/easy-registry-httpcache"
	"github.com/easydev-org/easy-registry/core/server"
)

func main() {
	listen := flag.String("listen", ":8080", "HTTP listen address")
	data := flag.String("data", "./data", "substrate root")
	selfBase := flag.String("self-base", "", "external base URL")
	proxy := flag.String("upstream-proxy", os.Getenv("HTTPS_PROXY"), "HTTP proxy for upstream fetches")
	flag.Parse()
	// Register every tree explicitly: importing the library does nothing on its
	// own (it is a library, not a plugin).
	for _, tree := range hcache.Trees {
		hcache.Register(tree)
	}
	if err := server.Serve(server.Options{
		Listen: *listen, DataDir: *data, Protocols: hcache.Trees,
		SelfBase: *selfBase, UpstreamProxy: *proxy, GCInterval: time.Hour, GCGrace: time.Hour,
	}); err != nil {
		log.Fatal(err)
	}
}
