package main

import (
	"context"
	"flag"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/vpnmirror/terraform-provider-aeza/internal/provider"
	"log"
)

var version = "dev"

func main() {
	debug := flag.Bool("debug", false, "run with debugger")
	flag.Parse()
	err := providerserver.Serve(context.Background(), provider.New(version), providerserver.ServeOpts{Address: "registry.opentofu.org/set-night/aeza", Debug: *debug})
	if err != nil {
		log.Fatal(err)
	}
}
