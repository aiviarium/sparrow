package signintest_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/aiviarium/sparrow/go/signin"
)

// The brand names the pages and the passkey prompt.
func TestBrand(t *testing.T) {
	e := newEnvWith(t, func(o *signin.Options) { o.Brand = "Example" })
	b := e.browser()
	res, page := b.get("/device")
	if want := `<p class="brand">Example</p>`; res.StatusCode != 200 || !strings.Contains(page, want) {
		t.Fatalf("the page does not carry the brand: %d %s", res.StatusCode, page)
	}
	in := e.invite(signin.Member)
	token, form := b.openLink(in.Link)
	body, _ := json.Marshal(map[string]string{"token": token, "name": "Ada Example"})
	code, opts := b.call("/passkey/register/begin", form, string(body))
	if code != 200 {
		t.Fatalf("register begin: %d %s", code, opts)
	}
	var out struct {
		PublicKey struct {
			RP struct {
				Name string `json:"name"`
			} `json:"rp"`
		} `json:"publicKey"`
	}
	if err := json.Unmarshal([]byte(opts), &out); err != nil {
		t.Fatal(err)
	}
	if out.PublicKey.RP.Name != "Example" {
		t.Fatalf("the passkey prompt says %q, not the brand", out.PublicKey.RP.Name)
	}
}

// The cookie prefix names the session and CSRF cookies.
func TestCookiePrefix(t *testing.T) {
	e := newEnvWith(t, func(o *signin.Options) { o.CookiePrefix = "example" })
	e.account(signin.Member, "Cy Example", "another long secret")
	b := e.browser()
	res, page := b.get("/device")
	if c := cookie(res, "__Host-example-csrf"); c == nil {
		t.Fatalf("no __Host-example-csrf cookie: %v", res.Header.Values("Set-Cookie"))
	}
	b.c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	res, _ = b.post("/login", page, url.Values{"next": {"/device"}, "login": {"cy example"}, "password": {"another long secret"}})
	if c := cookie(res, "__Host-example-session"); c == nil {
		t.Fatalf("no __Host-example-session cookie: %v", res.Header.Values("Set-Cookie"))
	}
}
