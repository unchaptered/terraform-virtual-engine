package dashboard

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHandlerServesResourcesJSONAndDashboardHTML(t *testing.T) {
	tmpDir := t.TempDir()
	resourcesPath := filepath.Join(tmpDir, "resources.json")
	appDir := filepath.Join(tmpDir, "app")

	if err := os.MkdirAll(appDir, 0o755); err != nil {
		t.Fatalf("create app dir: %v", err)
	}
	if err := os.WriteFile(resourcesPath, []byte(`{"resources":[{"address":"aws_vpc.main"}]}`), 0o644); err != nil {
		t.Fatalf("write resources: %v", err)
	}
	if err := os.WriteFile(filepath.Join(appDir, "index.html"), []byte(`<div id="root"></div>`), 0o644); err != nil {
		t.Fatalf("write index: %v", err)
	}

	handler := Handler(resourcesPath, appDir)

	resourcesResp := httptest.NewRecorder()
	handler.ServeHTTP(resourcesResp, httptest.NewRequest(http.MethodGet, "/resources.json", nil))
	if resourcesResp.Code != http.StatusOK {
		t.Fatalf("resources status = %d", resourcesResp.Code)
	}
	if !strings.Contains(resourcesResp.Body.String(), "aws_vpc.main") {
		t.Fatalf("resources body missing VPC: %s", resourcesResp.Body.String())
	}

	metadataResp := httptest.NewRecorder()
	handler.ServeHTTP(metadataResp, httptest.NewRequest(http.MethodGet, "/metadata.json", nil))
	if metadataResp.Code != http.StatusOK {
		t.Fatalf("metadata status = %d", metadataResp.Code)
	}
	if !strings.Contains(metadataResp.Body.String(), "resourcesPath") || !strings.Contains(metadataResp.Body.String(), filepath.Base(resourcesPath)) {
		t.Fatalf("metadata body missing resources path: %s", metadataResp.Body.String())
	}

	indexResp := httptest.NewRecorder()
	handler.ServeHTTP(indexResp, httptest.NewRequest(http.MethodGet, "/", nil))
	if indexResp.Code != http.StatusOK {
		t.Fatalf("index status = %d", indexResp.Code)
	}
	if !strings.Contains(indexResp.Body.String(), "root") {
		t.Fatalf("index body missing root: %s", indexResp.Body.String())
	}
}
