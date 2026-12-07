package web

import (
	"errors"
	"fmt"
	"strings"

	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/schema"
)

// AnnApply is the top-level annotation that says when a client applies a
// schema update: "hot", "reload" or "prompt" (sparrow.web.modules).
const AnnApply = "web.apply"

// ParseTopLevel checks the value of the reference hub's document extension
// ref.web: a CBOR map from top-level schema annotation keys, each starting
// with "web.", to their values. web.apply is one of "hot", "reload" and
// "prompt"; the other web.* keys are client configuration and any valid
// CBOR (sparrow.web.modules.client_configuration).
func ParseTopLevel(b []byte) (schema.Annotations, error) {
	if err := cbor.Validate(b, cbor.Options{}); err != nil {
		return nil, err
	}
	d := cbor.NewDecoder(b)
	n, err := d.MapHead()
	if err != nil {
		return nil, errors.New("ref.web is a map of web.* annotations")
	}
	out := schema.Annotations{}
	for i := 0; i < n; i++ {
		k, err := d.Text()
		if err != nil {
			return nil, errors.New("ref.web keys are text")
		}
		raw, err := d.Raw()
		if err != nil {
			return nil, err
		}
		if !strings.HasPrefix(k, "web.") {
			return nil, fmt.Errorf("ref.web: %q is not a top-level web.* annotation", k)
		}
		if k == AnnApply {
			s, err := cbor.NewDecoder(raw).Text()
			if err != nil || (s != "hot" && s != "reload" && s != "prompt") {
				return nil, errors.New(`web.apply is "hot", "reload" or "prompt"`)
			}
		}
		out[k] = raw
	}
	return out, nil
}
