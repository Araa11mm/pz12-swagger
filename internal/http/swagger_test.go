package httpx_test

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"testing"
)

func TestSwaggerUIAndGeneratedContract(t *testing.T) {
	api := newAPI()
	w := request(t, api, "GET", "/docs", "", "")
	requireStatus(t, w, http.StatusFound)
	if w.Header().Get("Location") != "/docs/index.html" {
		t.Fatalf("documentation redirect = %q", w.Header().Get("Location"))
	}
	w = request(t, api, "GET", "/docs/index.html", "", "")
	requireStatus(t, w, http.StatusOK)
	if !strings.Contains(w.Body.String(), "SwaggerUIBundle") {
		t.Fatal("Swagger UI initializer is missing")
	}
	match := regexp.MustCompile(`url:\s*("(?:\\.|[^"\\])*")`).FindStringSubmatch(w.Body.String())
	if len(match) != 2 {
		t.Fatal("API definition URL is missing from Swagger UI configuration")
	}
	var definitionURL string
	if err := json.Unmarshal([]byte(match[1]), &definitionURL); err != nil {
		t.Fatal(err)
	}
	if definitionURL != "/docs/doc.json" {
		t.Fatalf("API definition URL = %q, want /docs/doc.json", definitionURL)
	}
	w = request(t, api, "GET", "/docs/swagger-ui.css", "", "")
	requireStatus(t, w, http.StatusOK)
	if w.Body.Len() == 0 {
		t.Fatal("embedded Swagger UI stylesheet is empty")
	}
	w = request(t, api, "GET", "/docs/doc.json", "", "")
	requireStatus(t, w, http.StatusOK)
	var doc struct {
		Swagger     string                     `json:"swagger"`
		BasePath    string                     `json:"basePath"`
		Paths       map[string]map[string]any  `json:"paths"`
		Definitions map[string]json.RawMessage `json:"definitions"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Swagger != "2.0" || doc.BasePath != "/api/v1" {
		t.Fatalf("unexpected specification: version=%s basePath=%s", doc.Swagger, doc.BasePath)
	}
	for path, methods := range map[string][]string{
		"/notes":      {"get", "post"},
		"/notes/{id}": {"get", "patch", "delete"},
	} {
		for _, method := range methods {
			if _, ok := doc.Paths[path][method]; !ok {
				t.Errorf("missing documented operation: %s %s", method, path)
			}
		}
	}
	for _, name := range []string{"core.Note", "core.NoteCreate", "core.NoteUpdate", "core.ErrorResponse"} {
		if _, ok := doc.Definitions[name]; !ok {
			t.Errorf("missing documented model: %s", name)
		}
	}
	var create struct {
		Required []string `json:"required"`
	}
	if err := json.Unmarshal(doc.Definitions["core.NoteCreate"], &create); err != nil {
		t.Fatal(err)
	}
	if len(create.Required) != 1 || create.Required[0] != "title" {
		t.Fatalf("required creation fields = %v, want [title]", create.Required)
	}
}
