//ff:func feature=response type=util control=iteration dimension=1
//ff:what optStrings — reads optional string inputs by name (missing → "")
package response

import "github.com/tangine/tangine/go/pkg/tangine"

// optStrings reads each named optional string input (tangine.OptArg); the
// first input of another type is an error.
func optStrings(ctx tangine.Context, backing tangine.Backing, names ...string) (map[string]string, error) {
	out := make(map[string]string, len(names))
	for _, name := range names {
		v, err := tangine.OptArg[string](ctx, backing, name)
		if err != nil {
			return nil, err
		}
		out[name] = v
	}
	return out, nil
}
