package githubprovider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-github/v76/github"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// A fake GitHub API, the counterpart of loom's fake gh (tests/run.sh): no token, no network.
func fakeAPI(t *testing.T) (*client, map[string]*github.Label) {
	t.Helper()
	labels := map[string]*github.Label{}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/repos/o/r/labels/{name}", func(w http.ResponseWriter, r *http.Request) {
		l, ok := labels[r.PathValue("name")]
		if !ok {
			http.Error(w, `{"message":"Not Found"}`, http.StatusNotFound)
			return
		}
		_ = json.NewEncoder(w).Encode(l)
	})
	mux.HandleFunc("POST /api/v3/repos/o/r/labels", func(w http.ResponseWriter, r *http.Request) {
		var l github.Label
		_ = json.NewDecoder(r.Body).Decode(&l)
		labels[l.GetName()] = &l
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(l)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	gh, err := github.NewClient(nil).WithEnterpriseURLs(srv.URL, srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	return &client{gh: gh, owner: "o"}, labels
}

func TestLabelSchemaAndCreate(t *testing.T) {
	c, labels := fakeAPI(t)
	r := &labelResource{c: c}

	var meta resource.MetadataResponse
	r.Metadata(context.Background(), resource.MetadataRequest{ProviderTypeName: "github"}, &meta)
	if meta.TypeName != "github_label" {
		t.Fatalf("type name %q", meta.TypeName)
	}

	_, _, err := c.gh.Issues.CreateLabel(context.Background(), "o", "r", &github.Label{
		Name: github.Ptr("tackler:smoke"), Color: github.Ptr("c5def5"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if labels["tackler:smoke"].GetColor() != "c5def5" {
		t.Fatalf("label not stored: %+v", labels)
	}
	_, res, _ := c.gh.Issues.GetLabel(context.Background(), "o", "r", "missing")
	if res == nil || res.StatusCode != http.StatusNotFound {
		t.Fatalf("want 404 for a missing label")
	}
}
