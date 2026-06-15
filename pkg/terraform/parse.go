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
	"github.com/hashicorp/hcl/v2/hclsyntax"
)

// Document is the stable JSON contract consumed by the Web GUI.
type Document struct {
	SourcePath string     `json:"sourcePath"`
	Resources  []Resource `json:"resources"`
}

// Resource is a Terraform resource block normalized for visualization.
type Resource struct {
	Address   string   `json:"address"`
	Type      string   `json:"type"`
	Name      string   `json:"name"`
	Provider  string   `json:"provider"`
	DependsOn []string `json:"dependsOn"`
}

type resourceEntry struct {
	resource Resource
	refs     []string
}

// ParseDirectory reads .tf files in a directory and extracts Terraform resources.
func ParseDirectory(dir string) (Document, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return Document{}, err
	}

	parser := hclparse.NewParser()
	entriesByAddress := map[string]resourceEntry{}

	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".tf" {
			continue
		}

		path := filepath.Join(dir, entry.Name())
		file, diags := parser.ParseHCLFile(path)
		if diags.HasErrors() {
			return Document{}, fmt.Errorf("parse %s: %s", path, diags.Error())
		}

		resources, err := resourceEntriesFromBody(file.Body)
		if err != nil {
			return Document{}, fmt.Errorf("extract %s: %w", path, err)
		}
		for _, entry := range resources {
			entriesByAddress[entry.resource.Address] = entry
		}
	}

	knownResources := map[string]struct{}{}
	for address := range entriesByAddress {
		knownResources[address] = struct{}{}
	}

	sourcePath, err := filepath.Abs(dir)
	if err != nil {
		sourcePath = filepath.Clean(dir)
	}
	doc := Document{SourcePath: sourcePath, Resources: []Resource{}}
	for _, entry := range entriesByAddress {
		resource := entry.resource
		resource.DependsOn = filterKnownReferences(entry.refs, knownResources, resource.Address)
		doc.Resources = append(doc.Resources, resource)
	}

	sort.Slice(doc.Resources, func(i, j int) bool {
		return doc.Resources[i].Address < doc.Resources[j].Address
	})

	return doc, nil
}

func resourceEntriesFromBody(body hcl.Body) ([]resourceEntry, error) {
	content, _, diags := body.PartialContent(&hcl.BodySchema{
		Blocks: []hcl.BlockHeaderSchema{
			{Type: "resource", LabelNames: []string{"type", "name"}},
		},
	})
	if diags.HasErrors() {
		return nil, errors.New(diags.Error())
	}

	resources := make([]resourceEntry, 0, len(content.Blocks))
	for _, block := range content.Blocks {
		resourceType := block.Labels[0]
		name := block.Labels[1]
		resources = append(resources, resourceEntry{
			resource: Resource{
				Address:  resourceType + "." + name,
				Type:     resourceType,
				Name:     name,
				Provider: providerFromResourceType(resourceType),
			},
			refs: dependencyRefsFromBody(block.Body),
		})
	}

	return resources, nil
}

func dependencyRefsFromBody(body hcl.Body) []string {
	syntaxBody, ok := body.(*hclsyntax.Body)
	if !ok {
		return nil
	}

	refs := []string{}
	for _, attr := range syntaxBody.Attributes {
		for _, traversal := range attr.Expr.Variables() {
			if address, ok := resourceAddressFromTraversal(traversal); ok {
				refs = append(refs, address)
			}
		}
	}

	for _, block := range syntaxBody.Blocks {
		refs = append(refs, dependencyRefsFromBody(block.Body)...)
	}

	return refs
}

func resourceAddressFromTraversal(traversal hcl.Traversal) (string, bool) {
	if len(traversal) < 2 {
		return "", false
	}

	root, ok := traversal[0].(hcl.TraverseRoot)
	if !ok {
		return "", false
	}
	attr, ok := traversal[1].(hcl.TraverseAttr)
	if !ok {
		return "", false
	}

	return root.Name + "." + attr.Name, true
}

func filterKnownReferences(refs []string, knownResources map[string]struct{}, self string) []string {
	seen := map[string]struct{}{}
	filtered := []string{}
	for _, ref := range refs {
		if ref == self {
			continue
		}
		if _, ok := knownResources[ref]; !ok {
			continue
		}
		if _, ok := seen[ref]; ok {
			continue
		}
		seen[ref] = struct{}{}
		filtered = append(filtered, ref)
	}
	sort.Strings(filtered)
	return filtered
}

func providerFromResourceType(resourceType string) string {
	provider, _, ok := strings.Cut(resourceType, "_")
	if !ok {
		return ""
	}
	return provider
}
