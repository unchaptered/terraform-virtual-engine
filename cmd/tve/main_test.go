package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	terraformmodel "github.com/unchaptered/terraform-virtual-engine/pkg/terraform"
)

func TestRunParsePrintsResourceJSON(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	exitCode := run([]string{"parse", filepath.Join("..", "..", "test", "terraform", "aws-vpc-basic")}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected exit 0, got %d, stderr: %s", exitCode, stderr.String())
	}

	var got terraformmodel.Document
	if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
		t.Fatalf("parse output is not valid JSON: %v\noutput: %s", err, stdout.String())
	}

	if len(got.Resources) != 1 || got.Resources[0].Address != "aws_vpc.main" {
		t.Fatalf("unexpected parse output: %#v", got.Resources)
	}
}

func TestRunExportWritesResourceJSON(t *testing.T) {
	outPath := filepath.Join(t.TempDir(), "resources.json")
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	exitCode := run([]string{"export", filepath.Join("..", "..", "test", "terraform", "aws-vpc-basic"), "--out", outPath}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected exit 0, got %d, stderr: %s", exitCode, stderr.String())
	}

	if !strings.Contains(stdout.String(), outPath) {
		t.Fatalf("expected stdout to mention output path, got: %s", stdout.String())
	}

	if _, err := os.Stat(outPath); err != nil {
		t.Fatalf("expected exported file: %v", err)
	}
}

func TestRunDashboardDefaultsToDemoTerraformDirectory(t *testing.T) {
	outPath := filepath.Join(t.TempDir(), "resources.json")
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	exitCode := run([]string{"dashboard", "--out", outPath, "--serve=false"}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected exit 0, got %d, stderr: %s", exitCode, stderr.String())
	}

	gotBytes, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("expected dashboard workflow to prepare resources JSON: %v", err)
	}
	if !strings.Contains(string(gotBytes), "aws_vpc.main") {
		t.Fatalf("expected default dashboard resources to contain aws_vpc.main, got: %s", string(gotBytes))
	}
	if !strings.Contains(stdout.String(), "dashboard serve skipped") {
		t.Fatalf("expected dashboard skip message, got: %s", stdout.String())
	}
}

func TestRunDashboardAcceptsExplicitTerraformDirectory(t *testing.T) {
	outPath := filepath.Join(t.TempDir(), "resources.json")
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	exitCode := run([]string{"dashboard", filepath.Join("..", "..", "test", "terraform", "aws-vpc-basic"), "--out", outPath, "--serve=false"}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected exit 0, got %d, stderr: %s", exitCode, stderr.String())
	}

	if _, err := os.Stat(outPath); err != nil {
		t.Fatalf("expected dashboard workflow to prepare resources JSON: %v", err)
	}
}
