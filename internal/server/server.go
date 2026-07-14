package server

import (
	"sync"

	"github.com/tliron/glsp"
	protocol "github.com/tliron/glsp/protocol_3_16"

	dbdata "github.com/ernestoCruz05/mangolsp/db"
	"github.com/ernestoCruz05/mangolsp/internal/db"
)

const Name = "mangolsp"

type state struct {
	db *db.Database

	snippets bool

	mu   sync.Mutex
	docs map[string]string
}

func clientSupportsSnippets(params *protocol.InitializeParams) bool {
	ci := params.Capabilities.TextDocument
	if ci == nil || ci.Completion == nil || ci.Completion.CompletionItem == nil {
		return false
	}
	s := ci.Completion.CompletionItem.SnippetSupport
	return s != nil && *s
}

func New() (*protocol.Handler, error) {
	d, err := db.Load(dbdata.OptionsJSON, dbdata.OverlayTOML)
	if err != nil {
		return nil, err
	}
	s := &state{db: d, docs: map[string]string{}}

	handler := &protocol.Handler{
		Initialize:  s.initialize,
		Initialized: func(*glsp.Context, *protocol.InitializedParams) error { return nil },
		Shutdown:    func(*glsp.Context) error { return nil },
		SetTrace: func(_ *glsp.Context, _ *protocol.SetTraceParams) error {
			return nil
		},
		TextDocumentDidOpen:    s.didOpen,
		TextDocumentDidChange:  s.didChange,
		TextDocumentDidClose:   s.didClose,
		TextDocumentCompletion: s.completion,
		TextDocumentHover:      s.hover,
	}
	return handler, nil
}

func (s *state) initialize(context *glsp.Context, params *protocol.InitializeParams) (any, error) {
	s.snippets = clientSupportsSnippets(params)

	caps := protocol.ServerCapabilities{}
	syncKind := protocol.TextDocumentSyncKindFull
	openClose := true
	caps.TextDocumentSync = protocol.TextDocumentSyncOptions{
		OpenClose: &openClose,
		Change:    &syncKind,
	}
	caps.CompletionProvider = &protocol.CompletionOptions{
		TriggerCharacters: []string{"=", ","},
	}
	caps.HoverProvider = true

	return protocol.InitializeResult{
		Capabilities: caps,
		ServerInfo:   &protocol.InitializeResultServerInfo{Name: Name},
	}, nil
}

func (s *state) didOpen(ctx *glsp.Context, p *protocol.DidOpenTextDocumentParams) error {
	s.set(p.TextDocument.URI, p.TextDocument.Text)
	s.publish(ctx, p.TextDocument.URI)
	return nil
}

func (s *state) didChange(ctx *glsp.Context, p *protocol.DidChangeTextDocumentParams) error {
	for _, change := range p.ContentChanges {
		switch c := change.(type) {
		case protocol.TextDocumentContentChangeEventWhole:
			s.set(p.TextDocument.URI, c.Text)
		case protocol.TextDocumentContentChangeEvent:
			if c.Range == nil {
				s.set(p.TextDocument.URI, c.Text)
			}
		}
	}
	s.publish(ctx, p.TextDocument.URI)
	return nil
}

func (s *state) didClose(_ *glsp.Context, p *protocol.DidCloseTextDocumentParams) error {
	s.mu.Lock()
	delete(s.docs, p.TextDocument.URI)
	s.mu.Unlock()
	return nil
}

func (s *state) completion(_ *glsp.Context, p *protocol.CompletionParams) (any, error) {
	text, ok := s.get(p.TextDocument.URI)
	if !ok {
		return nil, nil
	}
	return Complete(text, int(p.Position.Line), int(p.Position.Character), s.db, s.snippets), nil
}

func (s *state) hover(_ *glsp.Context, p *protocol.HoverParams) (*protocol.Hover, error) {
	text, ok := s.get(p.TextDocument.URI)
	if !ok {
		return nil, nil
	}
	return Hover(text, int(p.Position.Line), int(p.Position.Character), s.db), nil
}

func (s *state) publish(ctx *glsp.Context, uri protocol.DocumentUri) {
	text, ok := s.get(uri)
	if !ok {
		return
	}
	diags := Diagnose(text, s.db)
	if diags == nil {
		diags = []protocol.Diagnostic{}
	}
	ctx.Notify(protocol.ServerTextDocumentPublishDiagnostics,
		protocol.PublishDiagnosticsParams{URI: uri, Diagnostics: diags})
}

func (s *state) set(uri protocol.DocumentUri, text string) {
	s.mu.Lock()
	s.docs[uri] = text
	s.mu.Unlock()
}

func (s *state) get(uri protocol.DocumentUri) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.docs[uri]
	return t, ok
}
