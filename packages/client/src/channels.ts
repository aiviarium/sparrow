// A call of any shape for the code a facet brings, over a Sparrow session (sparrow.views.code.channels): the call's
// input and output are JSON as the code holds them (sparrow.bridges.json), its byte streams are written and read at
// their JSON pointers, and every wait for credit is the code's own: `write` is answered once the call has taken the
// bytes. The client of the code bridge makes `host.stream` of it, with the session of the person signed in.

import { JsonForm, SparrowError, Status, schema, type ByteStreams, type ClientCall, type JsonProtocol, type Session } from '@aiviarium/sparrow';

/** Where a call's output goes. */
export interface ChannelSink {
  item(value: unknown): void;
  /** Bytes of the output's byte stream at the JSON pointer `path`, empty where the whole output is bytes. */
  data(path: string, bytes: Uint8Array, fin?: boolean): void;
  /** The end of the call: its result where the output is a single value, or the problem it failed with, by its message and, where the callee or the session gave one, its status name (`not_found`). */
  end(r?: { value?: unknown; error?: string; code?: string }): void;
}

/** What the code does to the input of a call: each is answered once the call's credit has let it go. */
export interface Channel {
  send(value: unknown): Promise<void>;
  write(path: string, bytes: Uint8Array, fin: boolean): Promise<void>;
  /** Ends the input: its items and each byte stream not yet ended. */
  close(): Promise<void>;
}

const forms = new WeakMap<schema.Facet, Map<JsonProtocol, JsonForm>>();

/** The JSON form of a facet's values, made once for each facet of a schema. */
function formOf(facet: schema.Facet, protocol: JsonProtocol): JsonForm {
  let byProtocol = forms.get(facet);
  if (!byProtocol) forms.set(facet, (byProtocol = new Map()));
  let form = byProtocol.get(protocol);
  if (!form) byProtocol.set(protocol, (form = new JsonForm(facet, protocol)));
  return form;
}

const invalid = (message: string) => new SparrowError(Status.invalid_argument, message);

/**
 * Makes a call of a method of the peer's facet `facetName`, as the person the session is signed in as, and returns the
 * channel of its input; its output goes to `sink` until it ends, or `signal` ends it. A call the peer has no method
 * for, or whose input is not in the JSON form of its type, throws; one the facet refuses or that fails ends with the
 * error. The JSON uses the names of `protocol`, as the hub's bridge for it does: `http` by default, the names the
 * code's `call` is made with.
 */
export function openChannel(session: Session, facetName: string, method: string, input: unknown, sink: ChannelSink, signal: AbortSignal, protocol: JsonProtocol = 'http'): Channel {
  const facet = session.peerFacet(facetName);
  if (!facet) throw new SparrowError(Status.unimplemented, `the hub has no facet ${JSON.stringify(facetName)}`);
  let found;
  try {
    found = schema.findMethodByName(facet, method);
  } catch (e) {
    throw invalid((e as Error).message);
  }
  if (!found) throw new SparrowError(Status.not_found, `facet ${facet.name} has no method ${JSON.stringify(method)}`);
  const m = found.method;
  const form = formOf(facet, protocol);
  // The input: a value whose byte streams are tokens the code writes at their JSON pointers, a stream of items, or bytes.
  const streams: ByteStreams = new Map();
  let value: unknown;
  if (!schema.isStream(m.input)) {
    try {
      value = form.read(m.input, input ?? null, streams);
    } catch (e) {
      throw invalid((e as Error).message);
    }
  }
  const tokens = new Map([...streams].map(([token, path]) => [path, token]));
  const open = new Map(streams); // the byte streams not yet ended, by token
  const call = session.open(facet.id, m.id, schema.isByteStream(m.input) ? undefined : value, { signal });
  void pump(call, form, m, sink, signal);

  const channel: Channel = {
    async send(item) {
      if (!schema.isStream(m.input)) throw invalid('the call takes no input stream');
      try {
        await call.send(form.read(m.input, item));
      } catch (e) {
        throw e instanceof SparrowError ? e : invalid((e as Error).message);
      }
    },
    async write(path, bytes, fin) {
      const token = tokens.get(path);
      if (token === undefined) throw invalid(`the call has no byte stream at ${JSON.stringify(path)}`);
      await call.sendBytes(token, bytes, fin);
      if (fin) open.delete(token);
    },
    async close() {
      for (const [path] of [...tokens].filter(([, token]) => open.has(token))) await channel.write(path, new Uint8Array(0), true);
      await call.end();
    },
  };
  return channel;
}

/** Reads the call's output into the sink: its items, its bytes and its end. */
async function pump(call: ClientCall, form: JsonForm, m: schema.Method, sink: ChannelSink, signal: AbortSignal): Promise<void> {
  const out = m.output;
  try {
    if (schema.isStream(out)) {
      for await (const item of call) sink.item(form.write(out[1], item));
      sink.end();
    } else if (schema.isByteStream(out)) {
      for await (const chunk of call.byteChunks(0)) sink.data('', chunk);
      sink.data('', new Uint8Array(0), true);
      await call.trailers; // the callee's End, or the error it ended with
      sink.end();
    } else {
      const result = await call.result();
      if (out === schema.T.unit) return sink.end({});
      // A result names its byte streams; the session keeps the bytes that came before it until they are read here.
      const streams: ByteStreams = new Map();
      const value = form.write(out, result, streams);
      await Promise.all(
        [...streams].map(async ([token, path]) => {
          for await (const chunk of call.byteChunks(token)) sink.data(path, chunk);
          sink.data(path, new Uint8Array(0), true);
        }),
      );
      if (streams.size) await call.trailers;
      sink.end({ value });
    }
  } catch (e) {
    if (!signal.aborted) sink.end({ error: (e as Error).message, ...(e instanceof SparrowError ? { code: e.code } : {}) });
  }
}
