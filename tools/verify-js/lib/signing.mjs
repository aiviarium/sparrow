// Independent Ed25519 / key_id / module acceptance logic (sparrow.web.signing),
// using Node's crypto only.

import { createHash, createPrivateKey, createPublicKey, sign, verify } from 'node:crypto';
import { concat, encTJ, hex, unhex, u8eq } from './cbor.mjs';

const MODULE_ID = /^[a-z0-9-]+(\.[a-z0-9-]+)*$/;

/** 9.4: module id follows the facet-name grammar and equals the facet name
 * (minus any '<peer-id>/') or starts with it and a dot. */
export function moduleInFacet(facetName, moduleId) {
  const i = facetName.indexOf('/');
  const name = i >= 0 ? facetName.slice(i + 1) : facetName;
  return MODULE_ID.test(moduleId) && (moduleId === name || moduleId.startsWith(`${name}.`));
}

const PKCS8_ED25519_PREFIX = unhex('302e020100300506032b657004220420');
const SPKI_ED25519_PREFIX = unhex('302a300506032b6570032100');

export function privateKeyFromSeed(seed) {
  return createPrivateKey({ key: Buffer.from(concat(PKCS8_ED25519_PREFIX, seed)), format: 'der', type: 'pkcs8' });
}

export function publicKeyRaw(privateKey) {
  const der = createPublicKey(privateKey).export({ format: 'der', type: 'spki' });
  return new Uint8Array(der.subarray(der.length - 32));
}

const publicKeyObject = (raw) =>
  createPublicKey({ key: Buffer.from(concat(SPKI_ED25519_PREFIX, raw)), format: 'der', type: 'spki' });

export const sha256 = (b) => new Uint8Array(createHash('sha256').update(b).digest());
/** The hash of an asset's bytes in schema-hash format: 0x01 || SHA-256. */
export const assetHash = (b) => concat([0x01], sha256(b));

export const ed25519Sign = (seed, msg) => new Uint8Array(sign(null, Buffer.from(msg), privateKeyFromSeed(seed)));
export const ed25519Verify = (pub, msg, sig) => verify(null, Buffer.from(msg), publicKeyObject(pub), Buffer.from(sig));

export { u8eq };

// The composite signature mldsa65-ed25519 (sparrow.security.composite):
// MLDSA65-Ed25519-SHA512 of RFC 10073, with Node's ML-DSA-65 (Node 24.7 and
// later) and Ed25519.
const COMPOSITE_PREFIX = 'CompositeAlgorithmSignatures2025';
export const COMPOSITE_LABEL = 'COMPSIG-MLDSA65-Ed25519-SHA512';
const PKCS8_MLDSA65_SEED_PREFIX = unhex('3034020100300b0609608648016503040312042280' + '20');
const enc = new TextEncoder();

/** Whether this Node has ML-DSA-65 (node:crypto 'ml-dsa-65'). */
export function hasMLDSA() {
  try {
    mldsaPrivateKey(new Uint8Array(32));
    return true;
  } catch {
    return false;
  }
}

const mldsaPrivateKey = (seed) =>
  createPrivateKey({ key: Buffer.from(concat(PKCS8_MLDSA65_SEED_PREFIX, seed)), format: 'der', type: 'pkcs8' });

/** The 1984-byte composite public key of a 64-byte seed (ML-DSA seed, then Ed25519 seed). */
export function compositePublicFromSeed(seed) {
  const ml = Buffer.from(createPublicKey(mldsaPrivateKey(seed.subarray(0, 32))).export({ format: 'jwk' }).pub, 'base64url');
  return concat(new Uint8Array(ml), publicKeyRaw(privateKeyFromSeed(seed.subarray(32))));
}

/** M' = prefix, label, len(ctx), ctx, SHA-512(msg). */
export function compositeRepresentative(msg, ctx) {
  const c = enc.encode(ctx);
  return concat(enc.encode(COMPOSITE_PREFIX), enc.encode(COMPOSITE_LABEL), [c.length], c, new Uint8Array(createHash('sha512').update(msg).digest()));
}

/** Both halves of a 3373-byte composite signature verify. */
export function compositeVerify(pub, msg, sig, ctx) {
  if (pub.length !== 1984 || sig.length !== 3373) return false;
  const rep = Buffer.from(compositeRepresentative(msg, ctx));
  const ml = createPublicKey({ key: { kty: 'AKP', alg: 'ML-DSA-65', pub: Buffer.from(pub.subarray(0, 1952)).toString('base64url') }, format: 'jwk' });
  const okM = verify(null, rep, { key: ml, context: Buffer.from(COMPOSITE_LABEL) }, Buffer.from(sig.subarray(0, 3309)));
  const okE = ed25519Verify(pub.subarray(1952), rep, sig.subarray(3309));
  return okM && okE;
}
