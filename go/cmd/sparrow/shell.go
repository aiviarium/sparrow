package main

import (
	"embed"
	"io/fs"
)

// The built-in shell, a sign-in, a list of facets and a renderer of views,
// as one page, a stylesheet and three modules (webDir in
// sparrow.reference_server). It is served at / where no webDir is set, and
// talks to the hub through the hosted HTTP bridge alone, as any other client
// could.
//
//go:embed shell/index.html shell/style.css shell/view.js shell/signin.js shell/code.js shell/app.js
var embedded embed.FS

var shellFiles, _ = fs.Sub(embedded, "shell")
