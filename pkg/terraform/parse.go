package terraform

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclparse"
)

// Document is the stable JSON contract consumed by the Web GUI.
type Document struct {
	Resources []Resource `json:"resources"`
}

// Resource is a Terraform resource block normalized for visualization.
type Resource struct {
	Address  string `json:"address"`
	Type     string `json:"type"`
	Name     string `json:"name"`
	Provider string `json:"provider"`
}

// ParseDirectory reads .tf files in a directory and extracts Terraform resources.
func ParseDirectory(dir string) (Document, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return Document{}, err
	}

	parser := hclparse.NewParser()
	doc := Document{Resources: []Resource{}}

	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".tf" {
			continue
		}

		path := filepath.Join(dir, entry.Name())
		file, diags := parser.ParseHCLFile(path)
		if diags.HasErrors() {
			return Document{}, fmt.Errorf("parse %s: %s", path, diags.Error())
		}

		resources, err := resourcesFromBody(file.Body)
		if err != nil {
			return Document{}, fmt.Errorf("extract %s: %w", path, err)
		}
		doc.Resources = append(doc.Resources, resources...)
	}

	sort.Slice(doc.Resources, func(i, j int) bool {
		return doc.Resources[i].Address < doc.Resources[j].Address
	})

	return doc, nil
}

func resourcesFromBody(body hcl.Body) ([]Resource, error) {
	content, _, diags := body.PartialContent(&hcl.BodySchema{
		Blocks: []hcl.BlockHeaderSchema{
			{Type: "resource", LabelNames: []string{"type", "name"}},
		},
	})
	if diags.HasErrors() {
		return nil, errors.New(diags.Error())
	}

	resources := make([]Resource, 0, len(content.Blocks))
	for _, block := range content.Blocks {
		resourceType := block.Labels[0]
		name := block.Labels[1]
		resources = append(resources, Resource{
			Address:  resourceType + "." + name,
			Type:     resourceType,
			Name:     name,
			Provider: providerFromResourceType(resourceType),
		})
	}

	return resources, nil
}

func providerFromResourceType(resourceType string) string {
	provider, _, ok := strings.Cut(resourceType, "_")
	if !ok {
		return ""
	}
	return provider
}
