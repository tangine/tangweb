//ff:func feature=response type=util control=iteration dimension=1
//ff:what TestHeader — 헤더가 쌓이고(Add) 앞 Value 는 바뀌지 않음, 응답 종류 뒤에도 남음, 입력 오류
package response

import (
	"reflect"
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestHeader(t *testing.T) {
	ctx := tangine.NewContext()
	h := func(n, v string) tangine.Backing {
		return tangine.Backing{tangine.InSpec{Name: "name", Value: n}, tangine.InSpec{Name: "value", Value: v}}
	}
	if err := Header(ctx, h("x-a", "1")); err != nil {
		t.Fatal(err)
	}
	before, _ := From(ctx)
	if err := Redirect(ctx, tangine.Backing{tangine.InSpec{Name: "location", Value: "/"}}); err != nil {
		t.Fatal(err)
	}
	if err := Header(ctx, h("X-A", "2")); err != nil {
		t.Fatal(err)
	}
	got, _ := From(ctx)
	if got.Kind != KindRedirect || !reflect.DeepEqual(got.Headers["X-A"], []string{"1", "2"}) || len(before.Headers["X-A"]) != 1 {
		t.Fatalf("got %#v, before %#v", got, before)
	}
	bad := []tangine.Backing{nil, h("", "v"), {tangine.InSpec{Name: "name", Value: "n"}}}
	for i, s := range bad {
		if err := Header(ctx, s); err == nil {
			t.Errorf("bad %d: want error", i)
		}
	}
}
