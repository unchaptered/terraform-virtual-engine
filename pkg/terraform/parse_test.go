package terraform

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestParseDirectoryExtractsTerraformResources(t *testing.T) {
	testCases := []struct {
		name       string
		fixtureDir string
	}{
		{name: "basic vpc", fixtureDir: "aws-vpc-basic"},
		{name: "network vpc with nat and igw", fixtureDir: "aws-vpc-network"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			fixturePath := filepath.Join("..", "..", "test", "terraform", tc.fixtureDir)
			got, err := ParseDirectory(fixturePath)
			if err != nil {
				t.Fatalf("ParseDirectory returned error: %v", err)
			}

			wantBytes, err := os.ReadFile(filepath.Join(fixturePath, "expected.resources.json"))
			if err != nil {
				t.Fatalf("read expected fixture: %v", err)
			}

			var want Document
			if err := json.Unmarshal(wantBytes, &want); err != nil {
				t.Fatalf("unmarshal expected fixture: %v", err)
			}
			want.SourcePath, err = filepath.Abs(fixturePath)
			if err != nil {
				t.Fatalf("resolve fixture path: %v", err)
			}

			if !reflect.DeepEqual(got, want) {
				gotJSON, _ := json.MarshalIndent(got, "", "  ")
				wantJSON, _ := json.MarshalIndent(want, "", "  ")
				t.Fatalf("unexpected resources\nwant: %s\n got: %s", wantJSON, gotJSON)
			}
		})
	}
}

func TestParseDirectoryExtractsResourceDependencies(t *testing.T) {
	got, err := ParseDirectory(filepath.Join("..", "..", "test", "terraform", "aws-vpc-network"))
	if err != nil {
		t.Fatalf("ParseDirectory returned error: %v", err)
	}

	resources := map[string]Resource{}
	for _, resource := range got.Resources {
		resources[resource.Address] = resource
	}

	wantNatDeps := []string{"aws_eip.nat", "aws_subnet.public"}
	if !reflect.DeepEqual(resources["aws_nat_gateway.main"].DependsOn, wantNatDeps) {
		t.Fatalf("nat gateway dependencies mismatch: %#v", resources["aws_nat_gateway.main"].DependsOn)
	}

	wantPrivateRouteTableDeps := []string{"aws_nat_gateway.main", "aws_vpc.main"}
	if !reflect.DeepEqual(resources["aws_route_table.private"].DependsOn, wantPrivateRouteTableDeps) {
		t.Fatalf("private route table dependencies mismatch: %#v", resources["aws_route_table.private"].DependsOn)
	}
}
