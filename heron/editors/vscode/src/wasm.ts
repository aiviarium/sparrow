// The language server the extension carries: the WebAssembly build of `heron lsp`
// in dist/, run on the WASI host of the wasm-wasi-core extension, in a worker of
// the desktop's extension host or of the browser's.
import * as vscode from "vscode";
import { Wasm, type WasmProcess } from "@vscode/wasm-wasi/v1";
import { createStdioOptions, startServer } from "@vscode/wasm-wasi-lsp";
import type { LanguageClientOptions, MessageTransports } from "vscode-languageclient";
import { documentSelector, fileSchemes, fromServer, serverArgs, toServer, type Folder } from "./lsp";

const module = "dist/heron-lsp.wasm";
let compiled: Promise<WebAssembly.Module> | undefined;

/** The module, compiled once for every start of the server in this window. */
function compile(ctx: vscode.ExtensionContext, wasm: Wasm): Promise<WebAssembly.Module> {
  compiled ??= wasm.compile(vscode.Uri.joinPath(ctx.extensionUri, module)).catch((e) => {
    compiled = undefined;
    throw e;
  });
  return compiled;
}

/** What the language client needs to run the carried server for the workspace's folders. */
export function carriedServer(ctx: vscode.ExtensionContext, out: vscode.LogOutputChannel): { serverOptions: () => Promise<MessageTransports>; options: Pick<LanguageClientOptions, "documentSelector" | "uriConverters"> } {
  const folders: Folder[] = (vscode.workspace.workspaceFolders ?? []).map((f) => ({ uri: f.uri.toString(), name: f.name }));
  const schemes = [...new Set([...fileSchemes, ...(vscode.workspace.workspaceFolders ?? []).map((f) => f.uri.scheme)])];
  const decoder = new TextDecoder();
  const serverOptions = async () => {
    const wasm = await Wasm.load();
    const process: WasmProcess = await wasm.createProcess("heron", compile(ctx, wasm), {
      args: serverArgs,
      stdio: createStdioOptions(),
      mountPoints: [{ kind: "workspaceFolder" }],
    });
    process.stderr?.onData((data) => out.info(decoder.decode(data).trimEnd()));
    return startServer(process);
  };
  return {
    serverOptions,
    options: {
      documentSelector: documentSelector(schemes),
      uriConverters: {
        code2Protocol: (uri) => toServer(uri.toString(), folders),
        protocol2Code: (value) => vscode.Uri.parse(fromServer(value, folders)),
      },
    },
  };
}
