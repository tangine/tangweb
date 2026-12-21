//ff:type feature=client type=model
//ff:what Funcs — the client package's TANGDOWN-callable functions (Describe)
package client

import "github.com/tangine/tangine/go/pkg/tangine"

// Funcs lists the functions TANGDOWN documents may call from this package.
var Funcs = tangine.Registry{
	"Describe": {Fn: Describe, Usage: `
in:
  ip: string
  user-agent: string
out:
  info: map[string]any
`},
}
