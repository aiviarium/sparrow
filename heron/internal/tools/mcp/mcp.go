// Package mcp serves a checked tree to agents over the Model Context
// Protocol, with the query package behind every tool.
package mcp

import (
	"context"
	"io"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aiviarium/sparrow/heron/internal/core/version"
	"github.com/aiviarium/sparrow/heron/internal/tools/query"
)

const (
	searchDescription   = "Find spec nodes by id, term, title or words, or the nodes a source file implements. Call it first to locate the rules for a task."
	readDescription     = "Read one spec node as Markdown with its references and what references it; for a rule, an exact checklist to compare an implementation against."
	checkDescription    = "Check the spec tree and list its problems, errors first."
	termDescription     = "Look up a domain term's definition and aliases."
	impactDescription   = "List what a change to a node or file touches: referencing nodes, covering scenarios and tests, implementing projects and contract surfaces."
	workflowDescription = "Call to read a Heron workflow's roles, steps and gates before running it."
)

// Serve runs the MCP server over stdio for one engine, until ctx ends or
// the input closes.
func Serve(ctx context.Context, eng *query.Engine, in io.Reader, out io.Writer) error {
	s := newServer(eng)
	return s.Run(ctx, &sdk.IOTransport{
		Reader: nopReadCloser{in},
		Writer: nopWriteCloser{out},
	})
}

// newServer builds the heron server and its six tools.
func newServer(eng *query.Engine) *sdk.Server {
	s := sdk.NewServer(&sdk.Implementation{Name: "heron", Version: version.Version}, nil)

	sdk.AddTool(s, &sdk.Tool{Name: "search", Description: searchDescription},
		func(ctx context.Context, req *sdk.CallToolRequest, in query.SearchIn) (*sdk.CallToolResult, query.SearchOut, error) {
			out, err := eng.Search(in)
			if err != nil {
				return nil, query.SearchOut{}, err
			}
			return text(out.Text()), out, nil
		})

	sdk.AddTool(s, &sdk.Tool{Name: "read", Description: readDescription},
		func(ctx context.Context, req *sdk.CallToolRequest, in readIn) (*sdk.CallToolResult, query.ReadOut, error) {
			out, err := eng.Read(in.ID)
			if err != nil {
				return nil, query.ReadOut{}, err
			}
			return text(out.Text()), out, nil
		})

	sdk.AddTool(s, &sdk.Tool{Name: "check", Description: checkDescription},
		func(ctx context.Context, req *sdk.CallToolRequest, in query.CheckIn) (*sdk.CallToolResult, query.CheckOut, error) {
			out, err := eng.Check(in)
			if err != nil {
				return nil, query.CheckOut{}, err
			}
			return text(out.Text()), out, nil
		})

	sdk.AddTool(s, &sdk.Tool{Name: "term", Description: termDescription},
		func(ctx context.Context, req *sdk.CallToolRequest, in termIn) (*sdk.CallToolResult, query.TermOut, error) {
			out, err := eng.Term(in.Name)
			if err != nil {
				return nil, query.TermOut{}, err
			}
			return text(out.Text()), out, nil
		})

	sdk.AddTool(s, &sdk.Tool{Name: "impact", Description: impactDescription},
		func(ctx context.Context, req *sdk.CallToolRequest, in query.ImpactIn) (*sdk.CallToolResult, query.ImpactOut, error) {
			out, err := eng.Impact(in)
			if err != nil {
				return nil, query.ImpactOut{}, err
			}
			return text(out.Text()), out, nil
		})

	sdk.AddTool(s, &sdk.Tool{Name: "workflow", Description: workflowDescription},
		func(ctx context.Context, req *sdk.CallToolRequest, in query.WorkflowIn) (*sdk.CallToolResult, query.WorkflowOut, error) {
			out, err := eng.Workflow(in)
			if err != nil {
				return nil, query.WorkflowOut{}, err
			}
			return text(out.Text()), out, nil
		})

	return s
}

type readIn struct {
	ID string `json:"id" jsonschema:"the stable id of the node to read"`
}

type termIn struct {
	Name string `json:"name" jsonschema:"the term's name or an alias"`
}

func text(s string) *sdk.CallToolResult {
	return &sdk.CallToolResult{Content: []sdk.Content{&sdk.TextContent{Text: s}}}
}

type nopReadCloser struct{ io.Reader }

func (nopReadCloser) Close() error { return nil }

type nopWriteCloser struct{ io.Writer }

func (nopWriteCloser) Close() error { return nil }
