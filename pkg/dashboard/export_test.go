package dashboard

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	terraformmodel "github.com/unchaptered/terraform-virtual-engine/pkg/terraform"
)

func TestExportWritesParsedTerraformResourcesToJSONFile(t *testing.T) {
	outPath := filepath.Join(t.TempDir(), "resources.json")

	if err := Export(filepath.Join("..", "..", "test", "terraform", "aws-vpc-basic"), outPath); err != nil {
		t.Fatalf("Export returned error: %v", err)
	}

	gotBytes, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("read exported file: %v", err)
	}

	var got terraformmodel.Document
	if err := json.Unmarshal(gotBytes, &got); err != nil {
		t.Fatalf("exported file is not valid resources JSON: %v", err)
	}

	want := terraformmodel.Document{Resources: []terraformmodel.Resource{{
		Address:  "aws_vpc.main",
		Type:     "aws_vpc",
		Name:     "main",
		Provider: "aws",
	}}}

	if len(got.Resources) != len(want.Resources) || got.Resources[0] != want.Resources[0] {
		t.Fatalf("unexpected exported resources: %#v", got.Resources)
	}
}
