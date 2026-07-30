package main

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/tliron/glsp"
	protocol "github.com/tliron/glsp/protocol_3_16"

	// Must include a backend implementation
	// See CommonLog for other options: https://github.com/tliron/commonlog
	_ "github.com/tliron/commonlog/simple"
)

var hexRegex = regexp.MustCompile(`#?[0-9a-fA-F]{6}\b`)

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
	cssCatalog := LoadCatalog()

	if len(cssCatalog) != 0 {
		for _, property := range cssCatalog {
			completionItems = append(completionItems, protocol.CompletionItem{
				Label:  property.Name,
				Detail: &property.Description,
			})
		}
		fmt.Fprintln(os.Stderr, "css catalog is loaded")
	} else {
		fmt.Fprintln(os.Stderr, "css catalog is empty")
	}

	return completionItems, nil
}

func getRGBValues(hex string) (protocol.Decimal, protocol.Decimal, protocol.Decimal, error) {
	if len(hex) > 0 && hex[0] == '#' {
		hex = hex[1:]
	}

	val, err := strconv.ParseUint(hex, 16, 32)
	if err != nil {
		return 0, 0, 0, err
	}

	r := protocol.Decimal(float64(((val >> 16) & 0xFF)) / 255.0)
	g := protocol.Decimal(float64(((val >> 8) & 0xFF)) / 255.0)
	b := protocol.Decimal(float64((val & 0xFF)) / 255.0)
	return r, g, b, nil
}

func getColorMap(document string) map[protocol.Range]protocol.Color {
	var colorMap = make(map[protocol.Range]protocol.Color)
	documentByLine := strings.Split(document, "\n")
	var variableColor = make(map[string]protocol.Color)
	for number, line := range documentByLine {
		defineMatches := hexRegex.FindAllStringIndex(line, -1)
		var tmpColor protocol.Color
		for _, val := range defineMatches {
			r, g, b, _ := getRGBValues(line[val[0]:val[1]])
			tmpColor = protocol.Color{Red: r, Green: g, Blue: b, Alpha: 1}
			colorMap[protocol.Range{
				Start: protocol.Position{
					Line:      protocol.UInteger(number),
					Character: protocol.UInteger(val[0]),
				},
				End: protocol.Position{
					Line:      protocol.UInteger(number),
					Character: protocol.UInteger(val[1]),
				},
			}] = tmpColor
			// TODO: Make a function for this utility
			if words := strings.Fields(line); strings.Contains(line, "@define-color") && len(words) > 1 {
				var builder strings.Builder
				builder.WriteString("@")
				builder.WriteString(words[1])
				variableColor[builder.String()] = tmpColor
			}
		}
		if defineMatches == nil {
			for key, value := range variableColor {
				var varRegex = regexp.MustCompile(key)
				if location := varRegex.FindAllStringIndex(line, -1); location != nil {
					colorMap[protocol.Range{
						Start: protocol.Position{
							Line:      protocol.UInteger(number),
							Character: protocol.UInteger(location[0][0]),
						},
						End: protocol.Position{
							Line:      protocol.UInteger(number),
							Character: protocol.UInteger(location[0][1]),
						},
					}] = value
				}
			}
		}

	}
	return colorMap
}

func TextDocumentColor(context *glsp.Context, params *protocol.DocumentColorParams) ([]protocol.ColorInformation, error) {
	fmt.Fprintf(os.Stderr, "TextDocumentColor has been called for file %s", params.TextDocument.URI)
	colorMap := getColorMap(documents[params.TextDocument.URI])
	var colorInfo []protocol.ColorInformation
	for key, val := range colorMap {
		colorInfo = append(colorInfo, protocol.ColorInformation{
			Range: key,
			Color: val,
		})
	}
	return colorInfo, nil
}
