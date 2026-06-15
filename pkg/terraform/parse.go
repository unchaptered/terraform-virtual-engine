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
	"github.com/zclconf/go-cty/cty"
)

// Document is the stable JSON contract consumed by the Web GUI.
type Document struct {
	SourcePath string     `json:"sourcePath"`
	Region     string     `json:"region,omitempty"`
	Resources  []Resource `json:"resources"`
}

// Resource is a Terraform resource block normalized for visualization.
type Resource struct {
	Address   string            `json:"address"`
	Type      string            `json:"type"`
	Name      string            `json:"name"`
	Provider  string            `json:"provider"`
	DependsOn []string          `json:"dependsOn"`
	Metadata  map[string]string `json:"metadata,omitempty"`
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
	region := ""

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
		if region == "" {
			region = providerRegionFromBody(file.Body, "aws")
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
	doc := Document{SourcePath: sourcePath, Region: region, Resources: []Resource{}}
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

func providerRegionFromBody(body hcl.Body, providerName string) string {
	content, _, diags := body.PartialContent(&hcl.BodySchema{
		Blocks: []hcl.BlockHeaderSchema{
			{Type: "provider", LabelNames: []string{"name"}},
		},
	})
	if diags.HasErrors() {
		return ""
	}

	for _, block := range content.Blocks {
		if len(block.Labels) != 1 || block.Labels[0] != providerName {
			continue
		}
		return literalAttributeValue(block.Body, "region")
	}
	return ""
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
				Metadata: metadataFromResourceBlock(resourceType, block.Body),
			},
			refs: dependencyRefsFromBody(block.Body),
		})
	}

	return resources, nil
}

func metadataFromResourceBlock(resourceType string, body hcl.Body) map[string]string {
	syntaxBody, ok := body.(*hclsyntax.Body)
	if !ok {
		return nil
	}

	metadata := map[string]string{}
	setTagNameMetadata(metadata, syntaxBody)
	switch resourceType {
	case "aws_subnet":
		setLiteralMetadata(metadata, syntaxBody, "cidrBlock", "cidr_block")
		setLiteralMetadata(metadata, syntaxBody, "availabilityZone", "availability_zone")
		setLiteralMetadata(metadata, syntaxBody, "mapPublicIpOnLaunch", "map_public_ip_on_launch")
	case "aws_route_table":
		if route := defaultRouteFromRouteTable(syntaxBody); route != "" {
			metadata["defaultRoute"] = route
		}
	}

	if len(metadata) == 0 {
		return nil
	}
	return metadata
}

func setTagNameMetadata(metadata map[string]string, body *hclsyntax.Body) {
	attr, ok := body.Attributes["tags"]
	if !ok {
		return
	}
	value, diags := attr.Expr.Value(nil)
	if diags.HasErrors() || !value.IsKnown() || value.IsNull() {
		return
	}
	iterator := value.ElementIterator()
	for iterator.Next() {
		key, tagValue := iterator.Element()
		if !key.IsKnown() || key.IsNull() || key.AsString() != "Name" {
			continue
		}
		if text, ok := ctyValueToString(tagValue); ok {
			metadata["nameTag"] = text
		}
		return
	}
}

func setLiteralMetadata(metadata map[string]string, body *hclsyntax.Body, metadataKey string, attrName string) {
	attr, ok := body.Attributes[attrName]
	if !ok {
		return
	}
	value, diags := attr.Expr.Value(nil)
	if diags.HasErrors() {
		return
	}
	if text, ok := ctyValueToString(value); ok {
		metadata[metadataKey] = text
	}
}

func ctyValueToString(value cty.Value) (string, bool) {
	if !value.IsKnown() || value.IsNull() {
		return "", false
	}
	switch value.Type() {
	case cty.String:
		return value.AsString(), true
	case cty.Bool:
		if value.True() {
			return "true", true
		}
		return "false", true
	default:
		return "", false
	}
}

func defaultRouteFromRouteTable(body *hclsyntax.Body) string {
	for _, block := range body.Blocks {
		if block.Type != "route" {
			continue
		}
		cidr := literalAttributeValue(block.Body, "cidr_block")
		if cidr != "0.0.0.0/0" {
			continue
		}
		if ref := firstReferenceForAttribute(block.Body, "gateway_id"); ref != "" {
			return "0.0.0.0/0 -> " + ref
		}
		if ref := firstReferenceForAttribute(block.Body, "nat_gateway_id"); ref != "" {
			return "0.0.0.0/0 -> " + ref
		}
	}
	return ""
}

func literalAttributeValue(body hcl.Body, attrName string) string {
	syntaxBody, ok := body.(*hclsyntax.Body)
	if !ok {
		return ""
	}
	attr, ok := syntaxBody.Attributes[attrName]
	if !ok {
		return ""
	}
	value, diags := attr.Expr.Value(nil)
	if diags.HasErrors() {
		return ""
	}
	text, _ := ctyValueToString(value)
	return text
}

func firstReferenceForAttribute(body hcl.Body, attrName string) string {
	syntaxBody, ok := body.(*hclsyntax.Body)
	if !ok {
		return ""
	}
	attr, ok := syntaxBody.Attributes[attrName]
	if !ok {
		return ""
	}
	for _, traversal := range attr.Expr.Variables() {
		if address, ok := resourceAddressFromTraversal(traversal); ok {
			return address
		}
	}
	return ""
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
