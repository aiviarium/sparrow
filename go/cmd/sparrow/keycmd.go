package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/aiviarium/sparrow/go/keyauth"
)

// keyMain is `sparrow key new|show|upgrade`: the key files that programs
// sign in with (sparrow.hub.identity).
func keyMain(args []string) {
	if err := runKey(args, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "sparrow key:", err)
		os.Exit(1)
	}
}

const keyUsage = `usage:
  sparrow key new [--type mldsa65-ed25519|ed25519] FILE   make a key (mldsa65-ed25519 by default)
  sparrow key show FILE                                   its type and principal
  sparrow key upgrade FILE                                replace an Ed25519 key with an mldsa65-ed25519 one, keeping the old as FILE.ed25519`

func runKey(args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New(keyUsage)
	}
	switch args[0] {
	case "new":
		fs := flag.NewFlagSet("key new", flag.ContinueOnError)
		typ := fs.String("type", string(keyauth.MLDSA65Ed25519), "the key type: mldsa65-ed25519 or ed25519")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if fs.NArg() != 1 {
			return errors.New(keyUsage)
		}
		t, err := keyauth.ParseKeyType(*typ)
		if err != nil {
			return err
		}
		path := fs.Arg(0)
		if _, err := os.Stat(path); err == nil {
			return fmt.Errorf("%s exists; remove it first, or upgrade it with sparrow key upgrade", path)
		}
		k, err := keyauth.GenerateType(t)
		if err != nil {
			return err
		}
		if err := k.Save(path); err != nil {
			return err
		}
		fmt.Fprintf(out, "%s key in %s\nprincipal %s\n", k.Type(), path, k.Principal())
		return nil
	case "show":
		if len(args) != 2 {
			return errors.New(keyUsage)
		}
		k, err := keyauth.Load(args[1])
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "type %s\nprincipal %s\n", k.Type(), k.Principal())
		return nil
	case "upgrade":
		if len(args) != 2 {
			return errors.New(keyUsage)
		}
		return upgradeKey(args[1], out)
	}
	return errors.New(keyUsage)
}

// upgradeKey writes an mldsa65-ed25519 key to path and keeps the Ed25519
// key there as path.ed25519. Grants never carry over from one principal to
// another, so it prints both and the order of the steps.
func upgradeKey(path string, out io.Writer) error {
	old, err := keyauth.Load(path)
	if err != nil {
		return err
	}
	if old.Type() != keyauth.Ed25519 {
		return fmt.Errorf("%s is already %s", path, old.Type())
	}
	keep := path + ".ed25519"
	if _, err := os.Stat(keep); err == nil {
		return fmt.Errorf("%s exists; move it away first", keep)
	}
	k, err := keyauth.GenerateType(keyauth.MLDSA65Ed25519)
	if err != nil {
		return err
	}
	if err := old.Save(keep); err != nil {
		return err
	}
	if err := k.Save(path); err != nil {
		return err
	}
	fmt.Fprintf(out, "%s now holds an %s key; the Ed25519 key is kept in %s.\n", path, k.Type(), keep)
	fmt.Fprintf(out, "old principal %s\nnew principal %s\n", old.Principal(), k.Principal())
	fmt.Fprintln(out, "Grant the new principal what the old one has, then remove the old one. Until then the program signs in as the new principal, with none of the old one's grants.")
	return nil
}

// explainKeyRefusal words the refusal of a hub from before composite keys,
// which reads a credential of six elements as malformed.
func explainKeyRefusal(k *keyauth.Key, err error) error {
	if err == nil || k.Type() == keyauth.Ed25519 || !strings.Contains(err.Error(), "a key credential is [public key") {
		return err
	}
	return fmt.Errorf("%w (this hub doesn't accept %s keys: upgrade it, or make an Ed25519 key with sparrow key new --type ed25519)", err, k.Type())
}
