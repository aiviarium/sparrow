// Command relsign makes the release-signing key and signs releases with it
// (sparrow.compat.signatures).
//
//	relsign keygen FILE          make a key, write its private half to FILE (mode 0600),
//	                             and print the line for go/releasesig/keys.txt
//	relsign sign [-keys F] SUMS  sign SUMS (a SHA256SUMS) into SUMS.sig with the key in
//	                             $AIVIARIUM_RELEASE_SIGNING_KEY
//	relsign verify [-keys F] SUMS
//	                             check SUMS.sig; a bad one fails, a missing one warns
//
// The private key is read only from the environment, never from an argument,
// so it stays out of process listings and CI logs. sign refuses a key that
// isn't among the trusted keys (the built-in list, or -keys), since every
// verifier would refuse a release signed with it.
package main

import (
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/aiviarium/sparrow/go/hybridsig"
	"github.com/aiviarium/sparrow/go/releasesig"
)

// KeyEnv is the environment variable that holds the private key: the
// contents of the file keygen writes. In CI it is the org secret of the same
// name.
const KeyEnv = "AIVIARIUM_RELEASE_SIGNING_KEY"

func main() {
	os.Exit(run(os.Args[1:], os.Getenv, os.Stdout, os.Stderr))
}

const usage = `usage:
  relsign keygen FILE
  relsign sign [-keys FILE] SHA256SUMS
  relsign verify [-keys FILE] SHA256SUMS
`

func run(args []string, getenv func(string) string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	var err error
	switch args[0] {
	case "keygen":
		err = keygen(args[1:], stdout, stderr)
	case "sign":
		err = sign(args[1:], getenv, stdout)
	case "verify":
		err = verify(args[1:], stdout, stderr)
	default:
		fmt.Fprint(stderr, usage)
		return 2
	}
	if err != nil {
		fmt.Fprintln(stderr, "relsign:", err)
		return 1
	}
	return 0
}

func keygen(args []string, stdout, stderr io.Writer) error {
	if len(args) != 1 {
		return errors.New("keygen takes the file to write the private key to")
	}
	path := args[0]
	k, err := hybridsig.GenerateKey()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err // an existing file is never replaced
	}
	if _, err := io.WriteString(f, privateText(k)); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	pub := k.PublicKey()
	fmt.Fprintln(stdout, releasesig.KeyText(pub))
	fmt.Fprintf(stderr, "fingerprint %s\n", releasesig.Fingerprint(pub))
	fmt.Fprintf(stderr, "The private key is in %s. Add the line above to go/releasesig/keys.txt, store the file's contents as the secret %s, and delete the file.\n", path, KeyEnv)
	return nil
}

func privateText(k *hybridsig.PrivateKey) string {
	return hybridsig.Name + " " + hex.EncodeToString(k.Seed()) + "\n"
}

func parsePrivate(s string) (*hybridsig.PrivateKey, error) {
	h, ok := strings.CutPrefix(strings.TrimSpace(s), hybridsig.Name+" ")
	if !ok {
		return nil, fmt.Errorf("$%s holds no %s key (as relsign keygen writes it)", KeyEnv, hybridsig.Name)
	}
	seed, err := hex.DecodeString(strings.TrimSpace(h))
	if err != nil || len(seed) != hybridsig.SeedSize {
		return nil, fmt.Errorf("$%s holds no %d-byte seed in hex", KeyEnv, hybridsig.SeedSize)
	}
	return hybridsig.NewPrivateKey(seed)
}

// sumsArgs parses [-keys FILE] SHA256SUMS and returns the trusted keys, the
// SHA256SUMS path and its contents.
func sumsArgs(name string, args []string) ([]*hybridsig.PublicKey, string, []byte, error) {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	keysFile := fs.String("keys", "", "a key list to trust instead of the built-in one")
	if err := fs.Parse(args); err != nil {
		return nil, "", nil, err
	}
	if fs.NArg() != 1 {
		return nil, "", nil, fmt.Errorf("%s takes one SHA256SUMS file", name)
	}
	keys := releasesig.Keys()
	if *keysFile != "" {
		b, err := os.ReadFile(*keysFile)
		if err != nil {
			return nil, "", nil, err
		}
		if keys, err = releasesig.ParseKeys(b); err != nil {
			return nil, "", nil, err
		}
	}
	path := fs.Arg(0)
	sums, err := os.ReadFile(path)
	return keys, path, sums, err
}

func sign(args []string, getenv func(string) string, stdout io.Writer) error {
	keys, path, sums, err := sumsArgs("sign", args)
	if err != nil {
		return err
	}
	text := getenv(KeyEnv)
	if text == "" {
		return fmt.Errorf("$%s is not set", KeyEnv)
	}
	k, err := parsePrivate(text)
	if err != nil {
		return err
	}
	fp := releasesig.Fingerprint(k.PublicKey())
	trusted := false
	for _, t := range keys {
		trusted = trusted || t.Equal(k.PublicKey())
	}
	if !trusted {
		return fmt.Errorf("the key %s is not a trusted release key; add it to go/releasesig/keys.txt first, or every verifier refuses the release", fp)
	}
	sig, err := releasesig.Sign(k, sums)
	if err != nil {
		return err
	}
	if _, err := releasesig.Check(sums, sig, keys); err != nil {
		return err
	}
	out := path + ".sig"
	if err := os.WriteFile(out, sig, 0o644); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "signed %s with %s into %s\n", path, fp, out)
	return nil
}

func verify(args []string, stdout, stderr io.Writer) error {
	keys, path, sums, err := sumsArgs("verify", args)
	if err != nil {
		return err
	}
	sig, err := os.ReadFile(path + ".sig")
	if errors.Is(err, os.ErrNotExist) {
		sig, err = nil, nil
	}
	if err != nil {
		return err
	}
	st, err := releasesig.Check(sums, sig, keys)
	if err != nil {
		return err
	}
	if !st.Signed {
		fmt.Fprintln(stderr, "relsign: warning:", st.Warning)
		return nil
	}
	fmt.Fprintf(stdout, "%s is signed by %s\n", path, st.Fingerprint)
	return nil
}
