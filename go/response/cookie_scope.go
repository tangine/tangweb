//ff:func feature=response type=util control=sequence
//ff:what cookieScope — set and clear cookies at the same name, path and domain
package response

import (
	"fmt"

	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func cookieScope(ctx toulmin.Context, backing toulmin.Backing, op string, keys ...string) (string, map[string]string, error) {
	name, err := toulmin.Arg[string](ctx, backing, "name")
	if err != nil {
		return "", nil, err
	}
	if name == "" {
		return "", nil, fmt.Errorf("response: %s: name is empty", op)
	}
	s, err := optStrings(ctx, backing, append([]string{"path", "domain"}, keys...)...)
	if err != nil {
		return "", nil, err
	}
	if s["path"] == "" {
		s["path"] = "/"
	}
	return name, s, nil
}
