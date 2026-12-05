#!/bin/sh
# Fails when code outside tests restricts TLS key exchange to classical groups
# (sparrow.security.key_exchange): a CurvePreferences that doesn't list
# X25519MLKEM768, or a GODEBUG that turns the hybrid groups off.
set -eu
cd "$(dirname "$0")/.."
bad=$(grep -rn --include='*.go' --exclude='*_test.go' 'CurvePreferences' . | grep -v 'X25519MLKEM768' || true)
godebug=$(grep -rnE --exclude-dir=.git --exclude='check-key-exchange.sh' 'tls(secp)?mlkem=0' . || true)
if [ -n "$bad$godebug" ]; then
	echo "Key exchange restricted to classical groups; offer X25519MLKEM768:"
	printf '%s\n%s\n' "$bad" "$godebug" | sed '/^$/d'
	exit 1
fi
