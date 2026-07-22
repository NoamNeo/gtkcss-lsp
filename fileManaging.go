package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/tliron/glsp"
	protocol "github.com/tliron/glsp/protocol_3_16"

	// Must include a backend implementation
	// See CommonLog for other options: https://github.com/tliron/commonlog
	_ "github.com/tliron/commonlog/simple"
)

var documents = make(map[string]string)
var documentVariables = make(map[string][]string)

func TextDocumentDidOpen(content *glsp.Context, params *protocol.DidOpenTextDocumentParams) error {
	uri := params.TextDocument.URI
	documents[uri] = params.TextDocument.Text
	fmt.Fprintf(os.Stderr, "opened %s (%d bytes)", uri, len(params.TextDocument.Text))
	// content.Notify("window/showMessage", protocol.ShowMessageParams{Type: 3, Message: "The client has opened a document"})
	documentVariables[uri] = parseTextDocumentVariables(documents[uri])
	return nil
}

func TextDocumentDidClose(context *glsp.Context, params *protocol.DidCloseTextDocumentParams) error {
	uri := params.TextDocument.URI
	delete(documents, uri)
	return nil
}

func TextDocumentDidChange(context *glsp.Context, params *protocol.DidChangeTextDocumentParams) error {
	uri := params.TextDocument.URI
	if len(params.ContentChanges) == 0 {
		return nil
	}
	change, ok := params.ContentChanges[0].(protocol.TextDocumentContentChangeEventWhole)
	if !ok {
		return fmt.Errorf("unexpected change type")
	}
	documents[uri] = change.Text
	fmt.Fprintf(os.Stderr, "changed %s  -> %d bytes", uri, len(change.Text))
	documentVariables[uri] = parseTextDocumentVariables(documents[uri])
	return nil
}

func parseTextDocumentVariables(content string) []string {
	formatContent := strings.Split(content, "\n")
	var outputSlice []string
	count := 0
	for _, line := range formatContent {
		words := strings.Fields(line)
		if strings.Contains(line, "@define-color") && len(words) > 1 {
			var builder strings.Builder
			builder.WriteString("@")
			builder.WriteString(words[1])
			variable := builder.String()
			outputSlice = append(outputSlice, variable)
			count++
		}
	}
	// fmt.Fprintf(os.Stderr, "Added %d gtk variables to map", count)
	return outputSlice
}

func TextDocumentCompletion(context *glsp.Context, params *protocol.CompletionParams) (any, error) {
	var completionItems []protocol.CompletionItem
	for _, variable := range documentVariables[params.TextDocument.URI] {
		completionItems = append(completionItems, protocol.CompletionItem{
			Label: variable,
		})
	}
	return completionItems, nil
}
