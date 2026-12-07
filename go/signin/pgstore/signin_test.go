package pgstore_test

import (
	"testing"

	"github.com/aiviarium/sparrow/go/signin"
	"github.com/aiviarium/sparrow/go/signin/internal/pgtest"
	"github.com/aiviarium/sparrow/go/signin/pgstore"
	"github.com/aiviarium/sparrow/go/signin/signintest"
)

func TestConformance(t *testing.T) {
	signintest.Run(t, func(t *testing.T) func() signin.Storage {
		url := pgtest.URL(t)
		return func() signin.Storage {
			s := pgstore.Storage{Pool: pgtest.Pool(t, url), Schema: "signin"}
			if err := s.Migrate(t.Context()); err != nil {
				t.Fatal(err)
			}
			return s
		}
	})
}
