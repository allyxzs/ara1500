package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1500"`) ||
		!strings.Contains(rec.Body.String(), `"porta":15000`) {
		t.Fatalf("health: %d %s", rec.Code, rec.Body.String())
	}
}

func TestI18nDictionariesEquivalent(t *testing.T) {
	m := regexp.MustCompile(`(?s)const I18N=(\{.*?\});`).FindStringSubmatch(PageHTML)
	if m == nil {
		t.Fatal("I18N dictionary not found in page")
	}
	var dicts map[string]map[string]string
	if err := json.Unmarshal([]byte(m[1]), &dicts); err != nil {
		t.Fatal(err)
	}
	for _, lang := range []string{"en", "pt", "es"} {
		if len(dicts[lang]) != len(dicts["en"]) {
			t.Fatalf("%s has %d keys, en has %d", lang, len(dicts[lang]), len(dicts["en"]))
		}
		for k, v := range dicts["en"] {
			if dicts[lang][k] == "" || v == "" {
				t.Fatalf("empty/missing key %s in %s", k, lang)
			}
		}
		if !strings.Contains(dicts[lang]["disclaimer"], map[string]string{"en": "does not replace a lawyer", "pt": "não substitui advogado", "es": "no sustituye a un abogado"}[lang]) {
			t.Fatalf("disclaimer missing lawyer caveat in %s", lang)
		}
	}
	for _, needle := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage", `lang="en"`} {
		if !strings.Contains(PageHTML, needle) {
			t.Fatalf("page missing %s", needle)
		}
	}
}

func TestReadmesLinkEachOther(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		s := string(raw)
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif"} {
			if !strings.Contains(s, link) {
				t.Fatalf("%s missing %s", f, link)
			}
		}
	}
	en, _ := os.ReadFile("README.md")
	pt, _ := os.ReadFile("README.pt-BR.md")
	es, _ := os.ReadFile("README.es.md")
	if !strings.Contains(string(en), "does **not** replace a lawyer") ||
		!strings.Contains(string(pt), "**não** substitui advogado") ||
		!strings.Contains(string(es), "**no** sustituye a un abogado") {
		t.Fatal("README legal disclaimer missing in some language")
	}
}

func TestDemoEndpoint(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != http.StatusOK || !json.Valid(rec.Body.Bytes()) {
		t.Fatalf("demo: %d %s", rec.Code, rec.Body.String())
	}
}
