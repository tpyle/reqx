// Command reqx is a command-line API request runner that lets you write,
// organise, and execute HTTP, HTTPS, gRPC, and GraphQL requests stored as
// TOML files. Requests can share a variable context, enabling multi-step
// flows such as login → fetch-profile, and can include built-in assertions
// to verify API behaviour.
package main

import "github.com/tpyle/reqx/cmd"

func main() {
	cmd.Execute()
}
