# Third-party notices

## RFC 10073 test vectors

`go/hybridsig/testdata/lamps-mldsa65-ed25519.json` holds the `id-MLDSA65-Ed25519-SHA512` case of the test vectors published with RFC 10073, *Composite Module-Lattice-Based Digital Signature Algorithm (ML-DSA) for Use in X.509 Public Key Infrastructure*, taken from the IETF LAMPS working group's repository (https://github.com/lamps-wg/draft-composite-sigs, `src/testvectors.json`). They are Code Components of an IETF document.

```
Copyright (c) 2026 IETF Trust and the persons identified as the
document authors.  All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions
are met:

- Redistributions of source code must retain the above copyright
  notice, this list of conditions and the following disclaimer.

- Redistributions in binary form must reproduce the above copyright
  notice, this list of conditions and the following disclaimer in the
  documentation and/or other materials provided with the distribution.

- Neither the name of Internet Society, IETF or IETF Trust, nor the
  names of specific contributors, may be used to endorse or promote
  products derived from this software without specific prior written
  permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
```

## Lucide icons

The SVG files in `heron/std/site/icons` are icons from Lucide (https://lucide.dev), used by the documentation sites `heron` builds. Lucide is under the ISC license. The hub's web shell draws a curated subset of them from `go/cmd/sparrow/shell/icons.js`, which holds their SVG markup. The same text is in `heron/std/site/icons/LICENSE`.

```
ISC License

Copyright (c) for portions of Lucide are held by Cole Bemis 2013-2022 as part of Feather (MIT). All other copyright (c) for Lucide are held by Lucide Contributors 2022.

Permission to use, copy, modify, and/or distribute this software for any
purpose with or without fee is hereby granted, provided that the above
copyright notice and this permission notice appear in all copies.

THE SOFTWARE IS PROVIDED "AS IS" AND THE AUTHOR DISCLAIMS ALL WARRANTIES
WITH REGARD TO THIS SOFTWARE INCLUDING ALL IMPLIED WARRANTIES OF
MERCHANTABILITY AND FITNESS. IN NO EVENT SHALL THE AUTHOR BE LIABLE FOR
ANY SPECIAL, DIRECT, INDIRECT, OR CONSEQUENTIAL DAMAGES OR ANY DAMAGES
WHATSOEVER RESULTING FROM LOSS OF USE, DATA OR PROFITS, WHETHER IN AN
ACTION OF CONTRACT, NEGLIGENCE OR OTHER TORTIOUS ACTION, ARISING OUT OF
OR IN CONNECTION WITH THE USE OR PERFORMANCE OF THIS SOFTWARE.
```

## Vale styles

The Vale styles `heron lint` offers beside a project's own are in `heron/internal/tools/prose/styles` (embedded in the binary), with the copy of the AI-tells rules the repository's own prose checks use in `heron/.vale/styles/ai-tells`. Two of them are taken from other projects, both under the MIT license.

`Heron`: the rules named after the Google style's (Contractions, Ellipses, ExcessiveClaims, Exclamation, FirstPerson, Gender, GenderBias, Latin, LyHyphens, OptionalPlurals, Ordinal, Periods, Slang, Spacing, Timeless, We, Will) are taken from https://github.com/errata-ai/Google, with errors lowered to warnings. The license is in `heron/internal/tools/prose/styles/Heron/LICENSE.Google`.

```
MIT License

Copyright (c) 2018 - 2019 Joseph Kato

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

`AITells`, and `ai-tells`: a fork of https://github.com/tbhb/vale-ai-tells. The license is in `heron/internal/tools/prose/styles/AITells/LICENSE`.

```
MIT License

Copyright (c) 2025-2026 Tony Burns

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

## Go libraries of the gRPC, gRPC-Web and Connect bridges

`go/bridge/grpchost` and the client bridges use three libraries as dependencies, unchanged, at the versions `go/go.mod` pins:

- `connectrpc.com/connect` (connect-go), Copyright 2021-2026 The Connect Authors, and `connectrpc.com/grpcreflect`, Copyright 2022-2025 The Connect Authors, both under the Apache License, Version 2.0 (http://www.apache.org/licenses/LICENSE-2.0). Neither carries a `NOTICE` file.
- `google.golang.org/protobuf` (protobuf-go), Copyright (c) 2018 The Go Authors, under the BSD 3-Clause License of its `LICENSE` file, with the additional patent grant of its `PATENTS` file.

## Oracle tests of the bridges

`go/bridge/oracle` is a Go module of its own that tests the bridges against independent implementations. Its libraries are dependencies of tests only, unchanged, at the versions its `go.mod` pins:

- `github.com/getkin/kin-openapi`, Copyright (c) 2017-2018 the project authors, under the MIT License of its `LICENSE` file.
- `github.com/creachadair/jrpc2`, Copyright (c) 2017, Michael J. Fromberger, and `github.com/gorilla/websocket`, Copyright (c) 2013 The Gorilla WebSocket Authors, both under the BSD licenses of their `LICENSE` files.
- `github.com/santhosh-tekuri/jsonschema`, `google.golang.org/grpc` (Copyright 2014 gRPC authors) and `github.com/bufbuild/protocompile` (Copyright 2020-2024 Buf Technologies, Inc.), all under the Apache License, Version 2.0 (http://www.apache.org/licenses/LICENSE-2.0). grpc-go's `NOTICE.txt` only repeats the licence.

`go/bridge/oracle/testdata` holds two JSON files as published, without changes: the OpenRPC meta-schema (`@open-rpc/meta-schema` 1.14.9, the OpenRPC authors) and the JSON Schema meta-schema it refers to (`@json-schema-tools/meta-schema` 1.8.3, the json-schema-tools authors), both under the Apache License, Version 2.0. The tests load them as they are, apart from a `$schema` line that the validator can't resolve offline.

## Codicons

The VS Code extension in `heron/editors/vscode` ships `codicon.ttf` from `@vscode/codicons` (https://github.com/microsoft/vscode-codicons), the icon font VS Code draws its own icons with, for the webviews of the views it opens. Codicons are Copyright (c) Microsoft Corporation, under the Creative Commons Attribution 4.0 International license (https://creativecommons.org/licenses/by/4.0/legalcode); the package's `LICENSE` holds the text. The font is not changed.
