package main

import (
	_ "embed"
	"encoding/json"
)

//go:embed css-properties.json
var stdCss []byte

type CSSSpec struct {
	Properties []Property `json:"properties"`
	AtRules    []AtRule   `json:"atRules"`
}

type Property struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Values      []string `json:"values"`
}

type AtRule struct {
	Name        string `json:"string"`
	Description string `json:"description"`
}

func LoadCatalog() map[string]Property {
	catalog := make(map[string]Property)

	var standardSpec CSSSpec
	json.Unmarshal(stdCss, &standardSpec)

	for _, prop := range standardSpec.Properties {
		catalog[prop.Name] = prop
	}

	return catalog
}
