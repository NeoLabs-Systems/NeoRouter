package catalog

import (
	"fmt"
	"net/http"
	"testing"
)

func TestPickerPreferencesPersistAndNeverChangeTheFullCatalog(t *testing.T) {
	api := newTestRoutes(t)
	var models []ListedModel
	for i := range 8 {
		models = append(models, ListedModel{ID: fmt.Sprintf("ok-%d", i), Kind: "chat"})
	}
	api.syncOne(t, models...)
	list := func(view string) []any {
		rec := api.do(t, http.MethodGet, "/api/v1/models"+view, "")
		if rec.Code != 200 {
			t.Fatal(rec.Body.String())
		}
		return decodeBody(t, rec)["models"].([]any)
	}
	full := list("")
	if len(full) != 8 || len(list("?view=picker")) != 6 {
		t.Fatal("wrong initial full or short view")
	}
	last := full[7].(map[string]any)["canonicalId"].(string)
	path := "/api/v1/model-picker/preferences"
	if rec := api.do(t, http.MethodPut, path, fmt.Sprintf(`{"showAll":false,"pinned":[%q,%q]}`, last, last)); rec.Code != 200 {
		t.Fatal(rec.Body.String())
	}
	if prefs := decodeBody(t, api.do(t, http.MethodGet, path, "")); len(prefs["pinned"].([]any)) != 1 {
		t.Fatal(prefs)
	}
	if rows := list("?view=picker"); len(rows) != 7 || rows[0].(map[string]any)["canonicalId"] != last {
		t.Fatal("pinned model missing")
	}
	if rec := api.do(t, http.MethodPut, path, `{"showAll":true,"pinned":[null]}`); rec.Code != 400 {
		t.Fatalf("invalid pin: %d", rec.Code)
	}
	if len(list("?view=picker-all")) != 8 || len(list("")) != 8 {
		t.Fatal("presentation preference changed underlying catalog")
	}
}
