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
//	  "slices":     {"rookery": {"scope": ["rookery.*", "host.*"]}},
//	  "interfaces": ["<hex interface document>"]
//	}
//
// Struct fields are keys named as in the interface (hub-admin 5.1), a
// union is an object with its variant name as the only key, and byte
// strings (values and map keys) are lowercase hex, the same keys
// Problem.path uses. Unknown keys are refused.

type jsonConfig struct {
	Nodes      map[string]*jsonNode  `json:"nodes"`
	Defaults   *map[string]string    `json:"defaults,omitempty"`
	Extensions *map[string]string    `json:"extensions,omitempty"`
	Grants     []jsonGrant           `json:"grants,omitempty"`
	Slices     map[string]*jsonSlice `json:"slices,omitempty"`
	Interfaces []string              `json:"interfaces,omitempty"`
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
	Dial       *jsonDial `json:"dial,omitempty"`
	Credential *string   `json:"credential,omitempty"`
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
	for _, b := range c.Interfaces {
		j.Interfaces = append(j.Interfaces, hex.EncodeToString(b))
	}
	for id, n := range c.Nodes {
		jn := &jsonNode{Link: &jsonLink{Credential: n.Link.Credential}, Peer: n.Peer, Enabled: n.Enabled, Extensions: hexMap(n.Extensions)}
		if d := n.Link.Dial; d != nil {
			jn.Link.Dial = &jsonDial{URL: d.URL, Pin: hex.EncodeToString(d.Pin), Credential: d.Credential}
		}
		if n.Link.Dial == nil && n.Link.Credential == nil {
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
	for i, h := range j.Interfaces {
		b, err := hex.DecodeString(h)
		if err != nil {
			return fmt.Errorf("interface %d: %v", i, err)
		}
		out.Interfaces = append(out.Interfaces, b)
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
		switch l := jn.Link; {
		case l.Dial != nil && l.Credential != nil, l.Dial == nil && l.Credential == nil:
			return fmt.Errorf("node %s: link is one of {\"dial\": ...} and {\"credential\": ...}", id)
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
