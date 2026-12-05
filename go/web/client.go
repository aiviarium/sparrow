package web

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/aiviarium/sparrow/go/schema"
)

// Client talks to a host's Web Profile endpoints as a browser client does.
type Client struct {
	// Base is the host's origin, e.g. "https://app.example.com".
	Base string
	HTTP *http.Client
	// Authorize adds the client's normal HTTP authentication (a cookie
	// jar in HTTP works too).
	Authorize func(*http.Request)
}

// HTTPError is a non-2xx answer.
type HTTPError struct {
	Status int
	Body   string
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("web: HTTP %d: %s", e.Status, strings.TrimSpace(e.Body))
}

func (c *Client) http() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return http.DefaultClient
}

func (c *Client) resolve(ref string) (string, error) {
	b, err := url.Parse(c.Base)
	if err != nil {
		return "", err
	}
	r, err := url.Parse(ref)
	if err != nil {
		return "", err
	}
	return b.ResolveReference(r).String(), nil
}

func (c *Client) do(ctx context.Context, method, ref string, body any) ([]byte, http.Header, error) {
	u, err := c.resolve(ref)
	if err != nil {
		return nil, nil, err
	}
	var payload []byte
	if body != nil {
		if payload, err = json.Marshal(body); err != nil {
			return nil, nil, err
		}
	}
	hc := c.http()
	if method != http.MethodGet {
		// net/http turns a POST into a GET on a 301 or 302, which a hub answers with 405. A front that sends
		// the hub's origin elsewhere (another port, say) is followed by hand instead, with the same method and
		// body, as long as it stays on the same host and does not leave HTTPS.
		cp := *hc
		cp.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
		hc = &cp
	}
	for hops := 0; ; hops++ {
		var rd io.Reader
		if payload != nil {
			rd = bytes.NewReader(payload)
		}
		req, err := http.NewRequestWithContext(ctx, method, u, rd)
		if err != nil {
			return nil, nil, err
		}
		if payload != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		if c.Authorize != nil {
			c.Authorize(req)
		}
		resp, err := hc.Do(req)
		if err != nil {
			return nil, nil, err
		}
		b, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
		resp.Body.Close()
		if err != nil {
			return nil, nil, err
		}
		if next := redirectTarget(req, resp); next != "" && method != http.MethodGet && hops < 5 {
			u = next
			continue
		}
		if resp.StatusCode/100 != 2 {
			return nil, resp.Header, &HTTPError{Status: resp.StatusCode, Body: string(b)}
		}
		return b, resp.Header, nil
	}
}

// redirectTarget is where a redirect answer points, when it may be followed with the request's method, body and
// credentials: the same host name (any port), and no step down from HTTPS.
func redirectTarget(req *http.Request, resp *http.Response) string {
	switch resp.StatusCode {
	case http.StatusMovedPermanently, http.StatusFound, http.StatusTemporaryRedirect, http.StatusPermanentRedirect:
	default:
		return ""
	}
	loc, err := req.URL.Parse(resp.Header.Get("Location"))
	if err != nil || loc.Hostname() != req.URL.Hostname() || (req.URL.Scheme == "https" && loc.Scheme != "https") {
		return ""
	}
	return loc.String()
}

// Connect posts a connect request (sparrow.web.connect). A program that loads no modules,
// such as a hub opening a mount, passes a ClientInfo with no Name, and the
// request then carries no client.
func (c *Client) Connect(ctx context.Context, info ClientInfo, knownSchemaHash []byte) (*ConnectResponse, error) {
	var req ConnectRequest
	if info.Name != "" {
		req.Client = &info
	}
	if knownSchemaHash != nil {
		req.KnownSchemaHash = EncodeHash(knownSchemaHash)
	}
	b, _, err := c.do(ctx, http.MethodPost, ConnectPath, req)
	if err != nil {
		return nil, err
	}
	var r ConnectResponse
	if err := json.Unmarshal(b, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

// Refresh posts the refresh form for the endpoint the client is connected
// to and returns the new ticket (sparrow.web.tickets).
func (c *Client) Refresh(ctx context.Context, endpoint string) (string, error) {
	req := map[string]any{"refresh": map[string]string{"endpoint": endpoint}}
	b, _, err := c.do(ctx, http.MethodPost, ConnectPath, req)
	if err != nil {
		return "", err
	}
	var r RefreshResponse
	if err := json.Unmarshal(b, &r); err != nil {
		return "", err
	}
	if r.Ticket == "" {
		return "", errors.New("web: the refresh answer holds no ticket")
	}
	return r.Ticket, nil
}

// Schema fetches a schema resource and checks it against its hash (sparrow.web.resources).
func (c *Client) Schema(ctx context.Context, ref string, hash []byte) (*schema.Schema, []byte, error) {
	b, _, err := c.do(ctx, http.MethodGet, ref, nil)
	if err != nil {
		return nil, nil, err
	}
	sc, err := schema.DecodeSchema(b)
	if err != nil {
		return nil, nil, err
	}
	h, err := sc.Hash()
	if err != nil {
		return nil, nil, err
	}
	if !bytes.Equal(h, hash) {
		return nil, nil, errors.New("web: the schema does not match its hash")
	}
	return sc, b, nil
}

// File fetches a module or asset file and checks its bytes against the
// hash its entry names (sparrow.web.modules: before running any module). It also returns the
// response headers (Cache-Control).
func (c *Client) File(ctx context.Context, ref string, hash []byte) ([]byte, http.Header, error) {
	b, hdr, err := c.do(ctx, http.MethodGet, ref, nil)
	if err != nil {
		return nil, hdr, err
	}
	if !bytes.Equal(FileHash(b), hash) {
		return nil, hdr, errors.New("web: the file does not match its signed hash")
	}
	return b, hdr, nil
}

// ---------------------------------------------------------------------------
// Accepting modules (sparrow.web.modules)
// ---------------------------------------------------------------------------

// ReasonHostAPI is why a client rejects a module whose hostApi range does
// not contain its host API version.
const ReasonHostAPI = "host_api_mismatch"

// Accept returns the modules of a schema a client with host API version
// hostAPI loads and the ones it rejects, with the reason each rejection
// reports in moduleRejected.
func Accept(sc *schema.Schema, hostAPI string) (accepted []*Entry, rejected []Rejection) {
	entries, bad := SchemaEntries(sc)
	rejected = append(rejected, bad...)
	for _, e := range entries {
		if r, err := ParseRange(e.HostAPI); err != nil || !r.Contains(hostAPI) {
			rejected = append(rejected, Rejection{Facet: e.Facet, ID: e.ID, Version: e.Version, Reason: ReasonHostAPI})
			continue
		}
		accepted = append(accepted, e)
	}
	return accepted, rejected
}
