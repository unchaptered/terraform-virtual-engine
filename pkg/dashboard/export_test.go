package dashboard

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	terraformmodel "github.com/unchaptered/terraform-virtual-engine/pkg/terraform"
)

func TestExportWritesParsedTerraformResourcesToJSONFile(t *testing.T) {
	outPath := filepath.Join(t.TempDir(), "resources.json")

	fixturePath := filepath.Join("..", "..", "test", "terraform", "aws-vpc-basic")
	if err := Export(fixturePath, outPath); err != nil {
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

	fixtureAbsPath, err := filepath.Abs(fixturePath)
	if err != nil {
		t.Fatalf("resolve fixture path: %v", err)
	}

	want := terraformmodel.Document{SourcePath: fixtureAbsPath, Region: "ap-northeast-2", Resources: []terraformmodel.Resource{{
		Address:   "aws_vpc.main",
		Type:      "aws_vpc",
		Name:      "main",
		Provider:  "aws",
		DependsOn: []string{},
		Metadata:  map[string]string{"nameTag": "main-vpc"},
	}}}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected exported resources: %#v", got.Resources)
	}
}
