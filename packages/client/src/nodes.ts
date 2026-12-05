// sparrow.nodes v1 (specs: sparrow/spec/hub_facets/nodes.heron): a hub's way of telling a session which facets of
// its schema are offline. The watch streams complete statuses, so a client keeps only the last one.

import { cbor, type Schema, type Session } from '@aiviarium/sparrow';

/** The facet's name. */
export const NODES_FACET_NAME = 'sparrow.nodes';

/** The interface hash of sparrow.nodes 1.0.0, the `implements` of the hub's facet (test-vectors/hubfacets.json, hubfacets/nodes/interface). */
export const NODES_INTERFACE_HASH: Uint8Array = cbor.fromHex(
  '0152e31aef0c810f549bfe0410af7f5cf00f6ef3ef42339d321525b7b37d40e18a',
);

/** The facet IDs a decoded `NodeStatus` lists as offline. Throws a TypeError when the value is not a NodeStatus. */
export function decodeNodeStatus(value: unknown): number[] {
  const offline = (value as { offline?: unknown } | null | undefined)?.offline;
  if (!Array.isArray(offline) || !offline.every((n) => Number.isSafeInteger(n) && n >= 0)) {
    throw new TypeError('sparrow.nodes: a NodeStatus is an object with a list of facet IDs, offline');
  }
  return offline as number[];
}

/**
 * Watches the offline facets of `schema`'s `sparrow.nodes` facet on `session`: `onStatus` gets the first status at
 * once and then each one the hub sends, every one the complete list. Does nothing, and returns a no-op, when the schema
 * has no facet of that name implementing the interface. The result stops the watch.
 */
export function watchNodeStatus(session: Session, schema: Schema, onStatus: (offline: number[]) => void): () => void {
  const facet = schema.facets.find(
    (f) =>
      f.name === NODES_FACET_NAME &&
      f.implements !== null &&
      f.implements.length === NODES_INTERFACE_HASH.length &&
      f.implements.every((b, i) => b === NODES_INTERFACE_HASH[i]),
  );
  if (!facet) return () => {};
  let stopped = false;
  const call = session.stream(facet.id, 'watch');
  void (async () => {
    try {
      for await (const item of call) {
        if (stopped) return;
        onStatus(decodeNodeStatus(item));
      }
    } catch {
      // The session ended, the watch was cancelled or the hub's answer was malformed: the statuses stop either way,
      // and the connection state says the rest.
    }
  })();
  return () => {
    if (stopped) return;
    stopped = true;
    call.cancel();
  };
}
