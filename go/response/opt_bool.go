//ff:func feature=response type=util control=sequence
//ff:what optBool — reads an optional bool input, def when it is missing
package response

import "github.com/tangine/tangine/go/pkg/tangine"

// optBool reads the bool input name; a missing input (or absent ctx path)
// gives def, a nil value false, another type an error.
func optBool(ctx tangine.Context, backing tangine.Backing, name string, def bool) (bool, error) {
	if _, ok := backing.Get(ctx, name); !ok {
		return def, nil
	}
	return tangine.OptArg[bool](ctx, backing, name)
}
