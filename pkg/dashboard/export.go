package dashboard

import (
	"encoding/json"
	"os"
	"path/filepath"

	terraformmodel "github.com/unchaptered/terraform-virtual-engine/pkg/terraform"
)

// Export parses a Terraform directory and writes the visualization JSON model.
func Export(terraformDir string, outPath string) error {
	doc, err := terraformmodel.ParseDirectory(terraformDir)
	if err != nil {
		return err
	}

	bytes, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	bytes = append(bytes, '\n')

	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return err
	}

	return os.WriteFile(outPath, bytes, 0o644)
}

// Prepare exports resources JSON for the future Web GUI dashboard workflow.
func Prepare(terraformDir string, outPath string) error {
	return Export(terraformDir, outPath)
}
