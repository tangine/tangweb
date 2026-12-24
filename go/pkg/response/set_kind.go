//ff:func feature=response type=util control=sequence
//ff:what setKind — stores a response-kind Value, keeping the Headers and Cookies already added
package response

import "github.com/tangine/tangine/go/pkg/tangine"

// setKind stores next as the response, carrying over the current Headers and
// Cookies (Header/Cookie dos may run before or after the kind do).
func setKind(ctx tangine.Context, next Value) {
	cur, _ := From(ctx)
	next.Headers = cur.Headers
	next.Cookies = cur.Cookies
	ctx.Set(CtxKey, next)
}
