package docs

import "errors"

// bundleTheme stands in for the bundler, which the WebAssembly build of the
// language server leaves out: it renders fragments with Options.NoTheme and
// loads no theme, so nothing there asks for a bundle.
func bundleTheme(spec, dir, out string, entries []string, css bool) ([]byte, []Asset, error) {
	return nil, nil, errors.New("bundling a theme needs the heron binary")
}
