//ff:func feature=response type=util control=sequence
//ff:what ClearCookie — do: 쿠키를 지우는 Set-Cookie (Max-Age=0) 를 더한다
package response

import (
	"net/http"

	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

// ClearCookie adds a Set-Cookie that deletes the cookie name (MaxAge -1,
// rendered as Max-Age=0 by net/http). The browser matches name, path and
// domain, so give the path (default "/") and domain the cookie was set with.
// Secure, HttpOnly and SameSite=Lax as Cookie's defaults.
//
//	{name: "sid"} 로 `response`.`ClearCookie` 한다
func ClearCookie(ctx toulmin.Context, backing toulmin.Backing) error {
	name, s, err := cookieScope(ctx, backing, "ClearCookie")
	if err != nil {
		return err
	}
	addCookie(ctx, &http.Cookie{Name: name, Path: s["path"], Domain: s["domain"], MaxAge: -1,
		Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	return nil
}
