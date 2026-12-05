package admin

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
)

// The JSON form of a document, for tools and people (sparrow admin):
//
//	{
//	  "nodes": {
//	    "remote": {"link": {"dial": {"url": "https://...", "pin": "<hex>", "credential": "secret-name"}}},
//	    "acme":   {"link": {"credential": "secret-name"}, "peer": false, "enabled": true,
//	               "extensions": {"key": "<hex CBOR>"}}
//	  },
//	  "defaults":   {"<hex interface hash>": "facet.name"},
//	  "extensions": {"key": "<hex CBOR>"},
//	  "grants":     [{"principal": "user:ada@login.example.com", "target": "acme.*", "level": "use"}],
//	  "slices":     {"rookery": {"scope": ["rookery.*", "host.*"]}}
//	}
//
// A node's link may also be a mount of another hub:
//
//	{"link": {"mount": {"key": {"url": "wss://...", "secret": "secret-name", "pin": "<hex>"}}}}
//	{"link": {"mount": {"login": {"origin": "https://...", "source": "source-name", "pin": "<hex>"}}}}
//
// where pin is left out when absent.
//
// Struct fields are keys named as in the interface (sparrow.hub_admin.interface.types), a
// union is an object with its variant name as the only key, and byte
// strings (values and map keys) are lowercase hex, the same keys
// Problem.path uses. Unknown keys are refused.

type jsonConfig struct {
	Nodes      map[string]*jsonNode  `json:"nodes"`
	Defaults   *map[string]string    `json:"defaults,omitempty"`
	Extensions *map[string]string    `json:"extensions,omitempty"`
	Grants     []jsonGrant           `json:"grants,omitempty"`
	Slices     map[string]*jsonSlice `json:"slices,omitempty"`
}

type jsonGrant struct {
	Principal string `json:"principal"`
	Target    string `json:"target"`
	Level     string `json:"level"`
}

type jsonSlice struct {
	Scope []string `json:"scope"`
}

type jsonNode struct {
	Link       *jsonLink          `json:"link"`
	Peer       *bool              `json:"peer,omitempty"`
	Enabled    *bool              `json:"enabled,omitempty"`
	Extensions *map[string]string `json:"extensions,omitempty"`
}

// The optional maps are pointers: an absent key is null in the document
// and {} an empty map, two different documents.

type jsonLink struct {
	Dial       *jsonDial  `json:"dial,omitempty"`
	Credential *string    `json:"credential,omitempty"`
	Mount      *jsonMount `json:"mount,omitempty"`
}

type jsonMount struct {
	Key   *jsonMountKey   `json:"key,omitempty"`
	Login *jsonMountLogin `json:"login,omitempty"`
}

type jsonMountKey struct {
	URL    string  `json:"url"`
	Secret string  `json:"secret"`
	Pin    *string `json:"pin,omitempty"`
}

type jsonMountLogin struct {
	Origin string  `json:"origin"`
	Source string  `json:"source"`
	Pin    *string `json:"pin,omitempty"`
}

func hexPin(b []byte) *string {
	if b == nil {
		return nil
	}
	h := hex.EncodeToString(b)
	return &h
}

func unhexPin(p *string) ([]byte, error) {
	if p == nil {
		return nil, nil
	}
	return hex.DecodeString(*p)
}

type jsonDial struct {
	URL        string `json:"url"`
	Pin        string `json:"pin"`
	Credential string `json:"credential"`
}

func hexMap(m map[string][]byte) *map[string]string {
	if m == nil {
		return nil
	}
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k] = hex.EncodeToString(v)
	}
	return &out
}

func unhexMap(pm *map[string]string, what string) (map[string][]byte, error) {
	if pm == nil || *pm == nil {
		return nil, nil
	}
	m := *pm
	out := make(map[string][]byte, len(m))
	for k, v := range m {
		b, err := hex.DecodeString(v)
		if err != nil {
			return nil, fmt.Errorf("%s %q: %v", what, k, err)
		}
		out[k] = b
	}
	return out, nil
}

// MarshalJSON writes the JSON form.
func (c *Config) MarshalJSON() ([]byte, error) {
	j := jsonConfig{Nodes: map[string]*jsonNode{}, Extensions: hexMap(c.Extensions)}
	if c.Defaults != nil {
		d := map[string]string{}
		for k, v := range c.Defaults {
			d[hex.EncodeToString([]byte(k))] = v
		}
		j.Defaults = &d
	}
	for _, g := range c.Grants {
		if g.Level != LevelView && g.Level != LevelUse && g.Level != LevelManage {
			return nil, fmt.Errorf("grant of %s on %s: level %d has no JSON form", g.Principal, g.Target, uint8(g.Level))
		}
		j.Grants = append(j.Grants, jsonGrant{g.Principal, g.Target, g.Level.String()})
	}
	for id, sl := range c.Slices {
		if j.Slices == nil {
			j.Slices = map[string]*jsonSlice{}
		}
		scope := []string{}
		if sl != nil && sl.Scope != nil {
			scope = sl.Scope
		}
		j.Slices[id] = &jsonSlice{Scope: scope}
	}
	for id, n := range c.Nodes {
		jn := &jsonNode{Link: &jsonLink{Credential: n.Link.Credential}, Peer: n.Peer, Enabled: n.Enabled, Extensions: hexMap(n.Extensions)}
		if d := n.Link.Dial; d != nil {
			jn.Link.Dial = &jsonDial{URL: d.URL, Pin: hex.EncodeToString(d.Pin), Credential: d.Credential}
		}
		if m := n.Link.Mount; m != nil {
			jm := &jsonMount{}
			switch {
			case m.Key != nil:
				jm.Key = &jsonMountKey{URL: m.Key.URL, Secret: m.Key.Secret, Pin: hexPin(m.Key.Pin)}
			case m.Login != nil:
				jm.Login = &jsonMountLogin{Origin: m.Login.Origin, Source: m.Login.Source, Pin: hexPin(m.Login.Pin)}
			default:
				return nil, fmt.Errorf("node %s: mount variant %d has no JSON form", id, m.UnknownTag)
			}
			jn.Link.Mount = jm
		}
		if n.Link.Dial == nil && n.Link.Credential == nil && n.Link.Mount == nil {
			return nil, fmt.Errorf("node %s: link variant %d has no JSON form", id, n.Link.UnknownTag)
		}
		j.Nodes[id] = jn
	}
	return json.Marshal(j)
}

// UnmarshalJSON reads the JSON form.
func (c *Config) UnmarshalJSON(b []byte) error {
	var j jsonConfig
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&j); err != nil {
		return err
	}
	out := Config{Nodes: map[string]*NodeConfig{}}
	var err error
	if out.Extensions, err = unhexMap(j.Extensions, "extension"); err != nil {
		return err
	}
	if j.Defaults != nil && *j.Defaults != nil {
		out.Defaults = map[string]string{}
		for k, v := range *j.Defaults {
			h, err := hex.DecodeString(k)
			if err != nil {
				return fmt.Errorf("defaults key %q: %v", k, err)
			}
			out.Defaults[string(h)] = v
		}
	}
	for i, g := range j.Grants {
		lv, err := ParseLevel(g.Level)
		if err != nil {
			return fmt.Errorf("grant %d: %v", i, err)
		}
		out.Grants = append(out.Grants, Grant{g.Principal, g.Target, lv})
	}
	for id, sl := range j.Slices {
		if sl == nil {
			return fmt.Errorf("slice %s: scope is required", id)
		}
		if out.Slices == nil {
			out.Slices = map[string]*Slice{}
		}
		out.Slices[id] = &Slice{Scope: append([]string{}, sl.Scope...)}
	}
	ids := make([]string, 0, len(j.Nodes))
	for id := range j.Nodes {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		jn := j.Nodes[id]
		if jn == nil || jn.Link == nil {
			return fmt.Errorf("node %s: link is required", id)
		}
		n := &NodeConfig{Peer: jn.Peer, Enabled: jn.Enabled}
		if n.Extensions, err = unhexMap(jn.Extensions, "extension"); err != nil {
			return fmt.Errorf("node %s: %v", id, err)
		}
		set := 0
		for _, ok := range []bool{jn.Link.Dial != nil, jn.Link.Credential != nil, jn.Link.Mount != nil} {
			if ok {
				set++
			}
		}
		switch l := jn.Link; {
		case set != 1:
			return fmt.Errorf("node %s: link is one of {\"dial\": ...}, {\"credential\": ...} and {\"mount\": ...}", id)
		case l.Mount != nil:
			m, err := l.Mount.toMount()
			if err != nil {
				return fmt.Errorf("node %s: %v", id, err)
			}
			n.Link = Mounted(m)
		case l.Dial != nil:
			pin, err := hex.DecodeString(l.Dial.Pin)
			if err != nil {
				return fmt.Errorf("node %s pin: %v", id, err)
			}
			n.Link = Dialed(Dial{URL: l.Dial.URL, Pin: pin, Credential: l.Dial.Credential})
		default:
			n.Link = DialIn(*l.Credential)
		}
		out.Nodes[id] = n
	}
	*c = out
	return nil
}

func (jm *jsonMount) toMount() (Mount, error) {
	switch {
	case jm.Key != nil && jm.Login == nil:
		pin, err := unhexPin(jm.Key.Pin)
		if err != nil {
			return Mount{}, fmt.Errorf("mount pin: %v", err)
		}
		return Mount{Key: &MountKey{URL: jm.Key.URL, Secret: jm.Key.Secret, Pin: pin}}, nil
	case jm.Login != nil && jm.Key == nil:
		pin, err := unhexPin(jm.Login.Pin)
		if err != nil {
			return Mount{}, fmt.Errorf("mount pin: %v", err)
		}
		return Mount{Login: &MountLogin{Origin: jm.Login.Origin, Source: jm.Login.Source, Pin: pin}}, nil
	}
	return Mount{}, fmt.Errorf("mount is one of {\"key\": ...} and {\"login\": ...}")
}
