//ff:func feature=response type=util control=sequence
//ff:what readCookie — reads Cookie's inputs into an *http.Cookie with secure defaults
package response

import (
	"fmt"
	"net/http"

	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

// readCookie reads name (required, non-empty), value, path (default "/"),
// domain, max-age, secure and http-only (default true), same-site (default
// lax). SameSite=None needs Secure.
func readCookie(ctx toulmin.Context, backing toulmin.Backing) (*http.Cookie, error) {
	name, s, err := cookieScope(ctx, backing, "Cookie", "value", "same-site")
	if err != nil {
		return nil, err
	}
	maxAge, err := toulmin.OptArg[int64](ctx, backing, "max-age")
	if err != nil {
		return nil, err
	}
	secure, err := optBool(ctx, backing, "secure", true)
	if err != nil {
		return nil, err
	}
	httpOnly, err := optBool(ctx, backing, "http-only", true)
	if err != nil {
		return nil, err
	}
	sameSite, err := parseSameSite(s["same-site"])
	if err != nil {
		return nil, err
	}
	if sameSite == http.SameSiteNoneMode && !secure {
		return nil, fmt.Errorf("response: Cookie: same-site none needs secure")
	}
	return &http.Cookie{Name: name, Value: s["value"], Path: s["path"], Domain: s["domain"], MaxAge: int(maxAge),
		Secure: secure, HttpOnly: httpOnly, SameSite: sameSite}, nil
}
