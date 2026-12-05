package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/hub"
	"github.com/aiviarium/sparrow/go/transport/webtransport"
)

// certificates serves the hub's certificates (Config.TLS, SelfSigned),
// reading their files again when they change.
type certificates struct {
	main  *certFile // tls.cert; nil without one
	self  *tls.Certificate
	names map[string]*certFile
	// Hash and pin of the certificate served at the start, both hex;
	// selfServed says whether that was the self-signed one.
	hash, pin  string
	selfServed bool
}

func newCertificates(c *Config, store *admin.Store, log *slog.Logger) (*certificates, error) {
	cs := &certificates{names: map[string]*certFile{}}
	now := time.Now()
	if c.TLS.Cert != "" {
		cs.main = &certFile{cert: c.TLS.Cert, key: c.TLS.Key, log: log}
	}
	if c.SelfSigned {
		hosts := c.Hosts
		if len(hosts) == 0 {
			hosts = []string{"127.0.0.1", "localhost"}
		}
		key, err := selfSignedKey(store, c.TLS.Key)
		if err != nil {
			return nil, err
		}
		cert, _, err := webtransport.SelfSignedWithKey(key, hosts...)
		if err != nil {
			return nil, err
		}
		cs.self = &cert
		if cs.main != nil && cs.main.get(now) == nil {
			log.Warn("tls.cert is not a current certificate for tls.key; serving the self-signed one until it is", "cert", c.TLS.Cert)
		}
	} else if cs.main != nil {
		if _, err := cs.main.load(now); err != nil {
			return nil, err
		}
	}
	for _, n := range c.TLS.Names {
		key := n.Key
		if key == "" {
			key = c.TLS.Key
		}
		cs.names[strings.ToLower(n.Name)] = &certFile{cert: n.Cert, key: key, log: log}
	}
	start := cs.pick("", now)
	if start == nil {
		return cs, nil // plain WebSocket only
	}
	leaf, err := x509.ParseCertificate(start.Certificate[0])
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(start.Certificate[0])
	cs.hash, cs.pin = hex.EncodeToString(sum[:]), hex.EncodeToString(hub.PinFor(leaf))
	cs.selfServed = start == cs.self
	return cs, nil
}

// pick is the certificate for a client that asked for name: that name's
// while it is usable, else tls.cert while it is, else the self-signed one.
func (cs *certificates) pick(name string, now time.Time) *tls.Certificate {
	if f := cs.names[strings.ToLower(name)]; f != nil {
		if c := f.get(now); c != nil {
			return c
		}
	}
	if cs.main != nil {
		if c := cs.main.get(now); c != nil {
			return c
		}
	}
	return cs.self
}

func (cs *certificates) config() *tls.Config {
	return &tls.Config{GetCertificate: func(h *tls.ClientHelloInfo) (*tls.Certificate, error) {
		if c := cs.pick(h.ServerName, time.Now()); c != nil {
			return c, nil
		}
		return nil, errors.New("no usable certificate")
	}}
}

// certRecheck is how often a certificate file is looked at for a change.
const certRecheck = 10 * time.Second

// certFile is a certificate and key in files, loaded again once the
// certificate file changes; get gives nil while it is missing, broken or
// not current.
type certFile struct {
	cert, key string
	log       *slog.Logger

	mu      sync.Mutex
	cur     *tls.Certificate
	mod     time.Time
	checked time.Time
}

func (f *certFile) get(now time.Time) *tls.Certificate {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.checked.IsZero() || now.Sub(f.checked) >= certRecheck {
		f.checked = now
		if st, err := os.Stat(f.cert); err == nil && !st.ModTime().Equal(f.mod) {
			f.mod = st.ModTime()
			if c, err := f.loadLocked(now); err != nil {
				f.log.Warn("cannot use a certificate", "cert", f.cert, "err", err)
				f.cur = nil
			} else {
				f.cur = c
			}
		}
	}
	if f.cur == nil || now.After(f.cur.Leaf.NotAfter) {
		return nil
	}
	return f.cur
}

func (f *certFile) load(now time.Time) (*tls.Certificate, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	c, err := f.loadLocked(now)
	if err == nil {
		f.cur, f.checked = c, now
		if st, err := os.Stat(f.cert); err == nil {
			f.mod = st.ModTime()
		}
	}
	return c, err
}

func (f *certFile) loadLocked(now time.Time) (*tls.Certificate, error) {
	c, err := tls.LoadX509KeyPair(f.cert, f.key)
	if err != nil {
		return nil, err
	}
	if c.Leaf == nil {
		if c.Leaf, err = x509.ParseCertificate(c.Certificate[0]); err != nil {
			return nil, err
		}
	}
	if now.Before(c.Leaf.NotBefore) || now.After(c.Leaf.NotAfter) {
		return nil, fmt.Errorf("%s is valid from %s to %s", f.cert, c.Leaf.NotBefore.Format(time.RFC3339), c.Leaf.NotAfter.Format(time.RFC3339))
	}
	return &c, nil
}

// selfSignedKeyFile keeps the key of the self-signed certificate in the
// data directory, unless tls.key names a file: the certificate is made anew
// at every start, but its SPKI pin, which nodes dialing in may check, stays
// the same.
const selfSignedKeyFile = "selfsigned.key"

func selfSignedKey(store *admin.Store, file string) (*ecdsa.PrivateKey, error) {
	var b []byte
	var err error
	if file != "" {
		b, err = os.ReadFile(file)
	} else {
		b, err = store.Read(selfSignedKeyFile)
	}
	if err == nil {
		return parseECKey(b)
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	der, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		return nil, err
	}
	pemKey := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: der})
	if file == "" {
		return key, store.Write(selfSignedKeyFile, pemKey)
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		return nil, err
	}
	return key, os.WriteFile(file, pemKey, 0o600)
}

func parseECKey(b []byte) (*ecdsa.PrivateKey, error) {
	blk, _ := pem.Decode(b)
	if blk == nil {
		return nil, errors.New("the self-signed certificate's key holds no PEM block")
	}
	if k, err := x509.ParseECPrivateKey(blk.Bytes); err == nil {
		return k, nil
	}
	k, err := x509.ParsePKCS8PrivateKey(blk.Bytes)
	if err != nil {
		return nil, err
	}
	ec, ok := k.(*ecdsa.PrivateKey)
	if !ok {
		return nil, errors.New("the self-signed certificate's key is not an ECDSA key")
	}
	return ec, nil
}
