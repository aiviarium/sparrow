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

export const DOMAIN = {
  module: 'sparrow-module-v1',
  cert: 'sparrow-cert-v1',
  revoked: 'sparrow-revoked-v1',
};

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
export const keyId = (pub) => sha256(pub).subarray(0, 16);
export const fileHash = (b) => concat([0x01], sha256(b));

/** Canonical CBOR of the two-element array [domain, value] (sparrow.web.signing). */
export const signedBytes = (domain, unsignedTJ) => encTJ([domain, unsignedTJ]);

export const ed25519Sign = (seed, msg) => new Uint8Array(sign(null, Buffer.from(msg), privateKeyFromSeed(seed)));
export const ed25519Verify = (pub, msg, sig) => verify(null, Buffer.from(msg), publicKeyObject(pub), Buffer.from(sig));

const bytesOf = (t) => unhex(t.$bytes);

/**
 * Accept or reject a module entry (tjson map with 'sig').
 * ctx: { roots: [Uint8Array], webKeys: [certificate tjson], revoked: revocation tjson, now: number }
 */
export function verifyModule(entry, ctx) {
  const roots = new Map(ctx.roots.map((p) => [hex(keyId(p)), p]));
  const revoked = new Set();
  const [seq, ids, rootId, rsig] = ctx.revoked;
  const rp = roots.get(hex(bytesOf(rootId)));
  if (rp && ed25519Verify(rp, signedBytes(DOMAIN.revoked, [seq, ids, rootId]), bytesOf(rsig))) {
    for (const id of ids) revoked.add(hex(bytesOf(id)));
  }
  const [kidT, sigT] = entry.sig;
  const kid = hex(bytesOf(kidT));
  let key = roots.get(kid); // root keys cannot be revoked
  if (!key) {
    if (revoked.has(kid)) return 'key_revoked';
    let reason = 'unknown_key';
    for (const c of ctx.webKeys) {
      const pub = bytesOf(c[0]);
      if (hex(keyId(pub)) !== kid) continue;
      const root = roots.get(hex(bytesOf(c[3])));
      const ns = c[1];
      if (!root) reason = 'unknown_root';
      else if (!ed25519Verify(root, signedBytes(DOMAIN.cert, c.slice(0, 4)), bytesOf(c[4]))) reason = 'bad_certificate_signature';
      else if (!ns.endsWith('.')) reason = 'namespace_missing_trailing_dot';
      else if (!(ctx.now < c[2].value)) reason = 'certificate_expired';
      else if (!Buffer.from(entry.id, 'utf8').subarray(0, Buffer.byteLength(ns, 'utf8')).equals(Buffer.from(ns, 'utf8'))) reason = 'namespace_not_covered';
      else { key = pub; break; }
    }
    if (!key) return reason;
  }
  const { sig, ...unsigned } = entry;
  if (!ed25519Verify(key, signedBytes(DOMAIN.module, unsigned), bytesOf(sigT))) return 'bad_module_signature';
  return 'ok';
}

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
