//ff:func feature=response type=util control=sequence
//ff:what Header — do: 응답 헤더 하나를 더한다 (응답 종류와 무관하게 남음)
package response

import (
	"fmt"
	"net/http"

	"github.com/tangine/tangine/go/pkg/tangine"
)

// Header adds one response header (name and value, both string, required;
// name non-empty). Values accumulate (http.Header.Add) and survive any
// response-kind do called before or after.
func Header(ctx tangine.Context, backing tangine.Backing) error {
	name, err := tangine.Arg[string](ctx, backing, "name")
	if err != nil {
		return err
	}
	if name == "" {
		return fmt.Errorf("response: Header: name is empty")
	}
	value, err := tangine.Arg[string](ctx, backing, "value")
	if err != nil {
		return err
	}
	cur, _ := From(ctx)
	h := cur.Headers.Clone()
	if h == nil {
		h = http.Header{}
	}
	h.Add(name, value)
	cur.Headers = h
	ctx.Set(CtxKey, cur)
	return nil
}
