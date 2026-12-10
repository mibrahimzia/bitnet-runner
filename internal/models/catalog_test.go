package models

import "testing"

func TestCatalogContainsDefaultBitNetModel(t *testing.T) {
	mgr := NewManager()
	catalog := mgr.ListCatalog()
	if len(catalog) == 0 {
		t.Fatal("expected non-empty model catalog")
	}

	item, ok := mgr.ResolveCatalogModel("")
	if !ok {
		t.Fatal("expected default catalog model to resolve")
	}
	if item.ID != "microsoft/bitnet-b1.58-2B-4T-gguf" {
		t.Errorf("unexpected default model ID: %s", item.ID)
	}
	if item.RepoURL != "https://huggingface.co/microsoft/bitnet-b1.58-2B-4T-gguf" {
		t.Errorf("unexpected repo URL: %s", item.RepoURL)
	}
}
