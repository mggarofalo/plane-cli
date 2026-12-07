package cmdgen

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mggarofalo/plane-cli/internal/api"
	"github.com/mggarofalo/plane-cli/internal/docs"
	"github.com/mggarofalo/plane-cli/internal/output"
)

func TestFindEnsureSpecs(t *testing.T) {
	t.Run("returns specs when create and list exist", func(t *testing.T) {
		cached := []docs.CachedSpec{
			{Spec: docs.EndpointSpec{Method: "GET", PathTemplate: "/api/v1/states/", EntryTitle: "List States"}},
			{Spec: docs.EndpointSpec{Method: "POST", PathTemplate: "/api/v1/states/", EntryTitle: "Create State"}},
			{Spec: docs.EndpointSpec{Method: "PATCH", PathTemplate: "/api/v1/states/{state_id}/", EntryTitle: "Update State"}},
		}

		specs := findEnsureSpecs("state", cached)
		if specs == nil {
			t.Fatal("expected specs, got nil")
		}
		if specs.create == nil {
			t.Error("expected create spec")
		}
		if specs.list == nil {
			t.Error("expected list spec")
		}
		if specs.update == nil {
			t.Error("expected update spec")
		}
	})

	t.Run("returns nil when no create spec", func(t *testing.T) {
		cached := []docs.CachedSpec{
			{Spec: docs.EndpointSpec{Method: "GET", PathTemplate: "/api/v1/states/"}},
		}

		specs := findEnsureSpecs("state", cached)
		if specs != nil {
			t.Error("expected nil when no create spec")
		}
	})

	t.Run("returns nil when no list spec", func(t *testing.T) {
		cached := []docs.CachedSpec{
			{Spec: docs.EndpointSpec{Method: "POST", PathTemplate: "/api/v1/states/"}},
		}

		specs := findEnsureSpecs("state", cached)
		if specs != nil {
			t.Error("expected nil when no list spec")
		}
	})

	t.Run("returns specs without update (update is optional)", func(t *testing.T) {
		cached := []docs.CachedSpec{
			{Spec: docs.EndpointSpec{Method: "GET", PathTemplate: "/api/v1/states/"}},
			{Spec: docs.EndpointSpec{Method: "POST", PathTemplate: "/api/v1/states/"}},
		}

		specs := findEnsureSpecs("state", cached)
		if specs == nil {
			t.Fatal("expected specs, got nil")
		}
		if specs.update != nil {
			t.Error("expected nil update spec")
		}
	})

	t.Run("prefers PATCH over PUT for update", func(t *testing.T) {
		cached := []docs.CachedSpec{
			{Spec: docs.EndpointSpec{Method: "GET", PathTemplate: "/api/v1/states/"}},
			{Spec: docs.EndpointSpec{Method: "POST", PathTemplate: "/api/v1/states/"}},
			{Spec: docs.EndpointSpec{Method: "PATCH", PathTemplate: "/api/v1/states/{state_id}/", EntryTitle: "Update via PATCH"}},
			{Spec: docs.EndpointSpec{Method: "PUT", PathTemplate: "/api/v1/states/{state_id}/", EntryTitle: "Update via PUT"}},
		}

		specs := findEnsureSpecs("state", cached)
		if specs == nil {
			t.Fatal("expected specs")
		}
		if specs.update.Method != "PATCH" {
			t.Errorf("expected PATCH, got %s", specs.update.Method)
		}
	})
}

func TestSearchPageForMatch(t *testing.T) {
	t.Run("matches by name in paginated response", func(t *testing.T) {
		resp := `{
			"results": [
				{"id": "aaa", "name": "Alpha"},
				{"id": "bbb", "name": "Beta"},
				{"id": "ccc", "name": "Gamma"}
			],
			"next_page_results": false
		}`

		id, cursor, err := searchPageForMatch([]byte(resp), "name", "beta")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if id != "bbb" {
			t.Errorf("expected bbb, got %s", id)
		}
		if cursor != "" {
			t.Errorf("expected empty cursor, got %s", cursor)
		}
	})

	t.Run("returns next cursor when no match and more pages", func(t *testing.T) {
		resp := `{
			"results": [
				{"id": "aaa", "name": "Alpha"}
			],
			"next_page_results": true,
			"next_cursor": "100:1:1"
		}`

		id, cursor, err := searchPageForMatch([]byte(resp), "name", "zeta")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if id != "" {
			t.Errorf("expected empty id, got %s", id)
		}
		if cursor != "100:1:1" {
			t.Errorf("expected cursor 100:1:1, got %s", cursor)
		}
	})

	t.Run("matches in plain array", func(t *testing.T) {
		resp := `[
			{"id": "x1", "name": "Foo"},
			{"id": "x2", "name": "Bar"}
		]`

		id, _, err := searchPageForMatch([]byte(resp), "name", "bar")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if id != "x2" {
			t.Errorf("expected x2, got %s", id)
		}
	})

	t.Run("matches by custom field", func(t *testing.T) {
		resp := `{
			"results": [
				{"id": "s1", "name": "Backlog", "group": "backlog"},
				{"id": "s2", "name": "In Progress", "group": "started"}
			]
		}`

		id, _, err := searchPageForMatch([]byte(resp), "group", "started")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if id != "s2" {
			t.Errorf("expected s2, got %s", id)
		}
	})

	t.Run("no match returns empty", func(t *testing.T) {
		resp := `{"results": [{"id": "a1", "name": "Alpha"}]}`

		id, _, _ := searchPageForMatch([]byte(resp), "name", "nonexistent")
		if id != "" {
			t.Errorf("expected empty, got %s", id)
		}
	})
}

func TestMatchItem(t *testing.T) {
	t.Run("matches case-insensitively", func(t *testing.T) {
		raw := json.RawMessage(`{"id": "123", "name": "Backlog"}`)
		id := matchItem(raw, "name", "backlog")
		if id != "123" {
			t.Errorf("expected 123, got %s", id)
		}
	})

	t.Run("returns empty for no match", func(t *testing.T) {
		raw := json.RawMessage(`{"id": "123", "name": "Backlog"}`)
		id := matchItem(raw, "name", "done")
		if id != "" {
			t.Errorf("expected empty, got %s", id)
		}
	})

	t.Run("returns empty for missing field", func(t *testing.T) {
		raw := json.RawMessage(`{"id": "123", "name": "Backlog"}`)
		id := matchItem(raw, "color", "red")
		if id != "" {
			t.Errorf("expected empty, got %s", id)
		}
	})

	t.Run("returns empty for missing id", func(t *testing.T) {
		raw := json.RawMessage(`{"name": "Backlog"}`)
		id := matchItem(raw, "name", "backlog")
		if id != "" {
			t.Errorf("expected empty, got %s", id)
		}
	})

	t.Run("returns empty for invalid JSON", func(t *testing.T) {
		raw := json.RawMessage(`not json`)
		id := matchItem(raw, "name", "test")
		if id != "" {
			t.Errorf("expected empty, got %s", id)
		}
	})

	t.Run("returns empty for non-string match field", func(t *testing.T) {
		raw := json.RawMessage(`{"id": "123", "count": 42}`)
		id := matchItem(raw, "count", "42")
		if id != "" {
			t.Errorf("expected empty, got %s", id)
		}
	})
}

func TestTopicSupportsEnsure(t *testing.T) {
	supported := []string{"issue", "label", "state", "cycle", "module", "project",
		"customer", "teamspace", "sticky", "initiative", "intake"}
	for _, topic := range supported {
		t.Run("supports "+topic, func(t *testing.T) {
			if !TopicSupportsEnsure(topic) {
				t.Errorf("expected %s to support ensure", topic)
			}
		})
	}

	excluded := []string{"activity", "comment", "attachment", "link", "worklog", "epic", "page", "member", "relation"}
	for _, topic := range excluded {
		t.Run("excludes "+topic, func(t *testing.T) {
			if TopicSupportsEnsure(topic) {
				t.Errorf("expected %s to be excluded from ensure", topic)
			}
		})
	}
}

func TestBuildEnsureUpdateURL(t *testing.T) {
	client := api.NewClient("https://example.com", "token", "my-ws", false, nil)

	t.Run("substitutes resource ID in path param", func(t *testing.T) {
		spec := &docs.EndpointSpec{
			Method:       "PATCH",
			PathTemplate: "/api/v1/workspaces/{workspace_slug}/projects/{project_id}/states/{state_id}/",
			Params: []docs.ParamSpec{
				{Name: "workspace_slug", Location: docs.ParamPath},
				{Name: "project_id", Location: docs.ParamPath},
				{Name: "state_id", Location: docs.ParamPath},
			},
		}

		url, err := buildEnsureUpdateURL(client, spec, "resource-uuid-123", "proj-uuid")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		expected := "https://example.com/api/v1/workspaces/my-ws/projects/proj-uuid/states/resource-uuid-123/"
		if url != expected {
			t.Errorf("expected %s, got %s", expected, url)
		}
	})
}

func TestBuildEnsureURL(t *testing.T) {
	client := api.NewClient("https://example.com", "token", "my-ws", false, nil)

	t.Run("substitutes workspace and project", func(t *testing.T) {
		spec := &docs.EndpointSpec{
			PathTemplate: "/api/v1/workspaces/{workspace_slug}/projects/{project_id}/states/",
		}

		url, err := buildEnsureURL(client, spec, "proj-uuid")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		expected := "https://example.com/api/v1/workspaces/my-ws/projects/proj-uuid/states/"
		if url != expected {
			t.Errorf("expected %s, got %s", expected, url)
		}
	})
}

func TestEnsureCreate(t *testing.T) {
	createCalled := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "GET" && r.URL.Path == "/api/v1/workspaces/test-ws/projects/proj-uuid/states/":
			// List returns empty results (no match)
			fmt.Fprint(w, `{"results": [], "next_page_results": false}`)
		case r.Method == "POST" && r.URL.Path == "/api/v1/workspaces/test-ws/projects/proj-uuid/states/":
			createCalled = true
			fmt.Fprint(w, `{"id": "new-state-uuid", "name": "NewState", "color": "#FF0000"}`)
		default:
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprintf(w, `{"detail": "not found: %s %s"}`, r.Method, r.URL.Path)
		}
	}))
	defer srv.Close()

	quiet := true
	deps := &Deps{
		NewClient: func() (*api.Client, error) {
			return api.NewClient(srv.URL, "test-token", "test-ws", false, nil), nil
		},
		RequireWorkspace: func(c *api.Client) error { return nil },
		RequireProject:   func() (string, error) { return "proj-uuid", nil },
		PaginationParams: func() api.PaginationParams { return api.PaginationParams{PerPage: 100} },
		Formatter:        func() output.Formatter { return output.New("json") },
		IsUUID:           func(s string) bool { return len(s) == 36 && s[8] == '-' },
		FlagQuiet:        &quiet,
	}

	specs := &ensureSpecs{
		create: &docs.EndpointSpec{
			Method:       "POST",
			PathTemplate: "/api/v1/workspaces/{workspace_slug}/projects/{project_id}/states/",
			Params: []docs.ParamSpec{
				{Name: "name", Location: docs.ParamBody, Type: "string"},
				{Name: "color", Location: docs.ParamBody, Type: "string"},
			},
		},
		list: &docs.EndpointSpec{
			Method:       "GET",
			PathTemplate: "/api/v1/workspaces/{workspace_slug}/projects/{project_id}/states/",
		},
		update: &docs.EndpointSpec{
			Method:       "PATCH",
			PathTemplate: "/api/v1/workspaces/{workspace_slug}/projects/{project_id}/states/{state_id}/",
			Params: []docs.ParamSpec{
				{Name: "state_id", Location: docs.ParamPath, Type: "string"},
			},
		},
	}

	cmd := BuildEnsureCommand("state", specs, deps)
	cmd.SetArgs([]string{"--name", "NewState", "--color", "#FF0000"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !createCalled {
		t.Error("expected create to be called")
	}
}

func TestEnsureUpdate(t *testing.T) {
	updateCalled := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "GET" && r.URL.Path == "/api/v1/workspaces/test-ws/projects/proj-uuid/states/":
			// List returns a matching state
			fmt.Fprint(w, `{"results": [{"id": "existing-uuid", "name": "ExistingState", "color": "#00FF00"}], "next_page_results": false}`)
		case r.Method == "PATCH" && r.URL.Path == "/api/v1/workspaces/test-ws/projects/proj-uuid/states/existing-uuid/":
			updateCalled = true
			fmt.Fprint(w, `{"id": "existing-uuid", "name": "ExistingState", "color": "#FF0000"}`)
		default:
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprintf(w, `{"detail": "not found: %s %s"}`, r.Method, r.URL.Path)
		}
	}))
	defer srv.Close()

	quiet := true
	deps := &Deps{
		NewClient: func() (*api.Client, error) {
			return api.NewClient(srv.URL, "test-token", "test-ws", false, nil), nil
		},
		RequireWorkspace: func(c *api.Client) error { return nil },
		RequireProject:   func() (string, error) { return "proj-uuid", nil },
		PaginationParams: func() api.PaginationParams { return api.PaginationParams{PerPage: 100} },
		Formatter:        func() output.Formatter { return output.New("json") },
		IsUUID:           func(s string) bool { return len(s) == 36 && s[8] == '-' },
		FlagQuiet:        &quiet,
	}

	specs := &ensureSpecs{
		create: &docs.EndpointSpec{
			Method:       "POST",
			PathTemplate: "/api/v1/workspaces/{workspace_slug}/projects/{project_id}/states/",
			Params: []docs.ParamSpec{
				{Name: "name", Location: docs.ParamBody, Type: "string"},
				{Name: "color", Location: docs.ParamBody, Type: "string"},
			},
		},
		list: &docs.EndpointSpec{
			Method:       "GET",
			PathTemplate: "/api/v1/workspaces/{workspace_slug}/projects/{project_id}/states/",
		},
		update: &docs.EndpointSpec{
			Method:       "PATCH",
			PathTemplate: "/api/v1/workspaces/{workspace_slug}/projects/{project_id}/states/{state_id}/",
			Params: []docs.ParamSpec{
				{Name: "state_id", Location: docs.ParamPath, Type: "string"},
			},
		},
	}

	cmd := BuildEnsureCommand("state", specs, deps)
	cmd.SetArgs([]string{"--name", "ExistingState", "--color", "#FF0000"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !updateCalled {
		t.Error("expected update to be called")
	}
}

func TestEnsureCustomMatchField(t *testing.T) {
	updateCalled := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "GET":
			fmt.Fprint(w, `{"results": [{"id": "id1", "name": "State1", "color": "#FF0000"}, {"id": "id2", "name": "State2", "color": "#00FF00"}], "next_page_results": false}`)
		case "PATCH":
			updateCalled = true
			fmt.Fprint(w, `{"id": "id2", "name": "State2", "color": "#0000FF"}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	quiet := true
	deps := &Deps{
		NewClient: func() (*api.Client, error) {
			return api.NewClient(srv.URL, "test-token", "test-ws", false, nil), nil
		},
		RequireWorkspace: func(c *api.Client) error { return nil },
		RequireProject:   func() (string, error) { return "proj-uuid", nil },
		PaginationParams: func() api.PaginationParams { return api.PaginationParams{PerPage: 100} },
		Formatter:        func() output.Formatter { return output.New("json") },
		IsUUID:           func(s string) bool { return len(s) == 36 && s[8] == '-' },
		FlagQuiet:        &quiet,
	}

	specs := &ensureSpecs{
		create: &docs.EndpointSpec{
			Method:       "POST",
			PathTemplate: "/api/v1/workspaces/{workspace_slug}/projects/{project_id}/states/",
			Params: []docs.ParamSpec{
				{Name: "name", Location: docs.ParamBody, Type: "string"},
				{Name: "color", Location: docs.ParamBody, Type: "string"},
			},
		},
		list: &docs.EndpointSpec{
			Method:       "GET",
			PathTemplate: "/api/v1/workspaces/{workspace_slug}/projects/{project_id}/states/",
		},
		update: &docs.EndpointSpec{
			Method:       "PATCH",
			PathTemplate: "/api/v1/workspaces/{workspace_slug}/projects/{project_id}/states/{state_id}/",
			Params: []docs.ParamSpec{
				{Name: "state_id", Location: docs.ParamPath, Type: "string"},
			},
		},
	}

	cmd := BuildEnsureCommand("state", specs, deps)
	cmd.SetArgs([]string{"--match-field", "color", "--color", "#00FF00", "--name", "RenamedState"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !updateCalled {
		t.Error("expected update to be called when matching by color")
	}
}

func TestEnsureDryRun(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("HTTP request should not be made in dry-run mode")
	}))
	defer srv.Close()

	dryRun := true
	quiet := true
	deps := &Deps{
		NewClient: func() (*api.Client, error) {
			return api.NewClient(srv.URL, "test-token", "test-ws", false, nil), nil
		},
		RequireWorkspace: func(c *api.Client) error { return nil },
		RequireProject:   func() (string, error) { return "proj-uuid", nil },
		PaginationParams: func() api.PaginationParams { return api.PaginationParams{PerPage: 100} },
		Formatter:        func() output.Formatter { return output.New("json") },
		IsUUID:           func(s string) bool { return len(s) == 36 && s[8] == '-' },
		FlagDryRun:       &dryRun,
		FlagQuiet:        &quiet,
	}

	specs := &ensureSpecs{
		create: &docs.EndpointSpec{
			Method:       "POST",
			PathTemplate: "/api/v1/workspaces/{workspace_slug}/projects/{project_id}/states/",
			Params: []docs.ParamSpec{
				{Name: "name", Location: docs.ParamBody, Type: "string"},
			},
		},
		list: &docs.EndpointSpec{
			Method:       "GET",
			PathTemplate: "/api/v1/workspaces/{workspace_slug}/projects/{project_id}/states/",
		},
	}

	cmd := BuildEnsureCommand("state", specs, deps)
	cmd.SetArgs([]string{"--name", "TestState"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestEnsureMissingMatchField(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("should not make requests when match field is missing")
	}))
	defer srv.Close()

	deps := &Deps{
		NewClient: func() (*api.Client, error) {
			return api.NewClient(srv.URL, "test-token", "test-ws", false, nil), nil
		},
		RequireWorkspace: func(c *api.Client) error { return nil },
		RequireProject:   func() (string, error) { return "proj-uuid", nil },
		PaginationParams: func() api.PaginationParams { return api.PaginationParams{PerPage: 100} },
		Formatter:        func() output.Formatter { return output.New("json") },
		IsUUID:           func(s string) bool { return len(s) == 36 && s[8] == '-' },
	}

	specs := &ensureSpecs{
		create: &docs.EndpointSpec{
			Method:       "POST",
			PathTemplate: "/api/v1/workspaces/{workspace_slug}/projects/{project_id}/states/",
			Params: []docs.ParamSpec{
				{Name: "name", Location: docs.ParamBody, Type: "string"},
				{Name: "color", Location: docs.ParamBody, Type: "string"},
			},
		},
		list: &docs.EndpointSpec{
			Method:       "GET",
			PathTemplate: "/api/v1/workspaces/{workspace_slug}/projects/{project_id}/states/",
		},
	}

	// Don't provide --name (default match field)
	cmd := BuildEnsureCommand("state", specs, deps)
	cmd.SetArgs([]string{"--color", "#FF0000"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error for missing match field, got nil")
	}
	if !contains(err.Error(), "match field") {
		t.Errorf("expected error about match field, got: %v", err)
	}
}

func TestEnsureNoFlagsSet(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("should not make requests when no flags set")
	}))
	defer srv.Close()

	deps := &Deps{
		NewClient: func() (*api.Client, error) {
			return api.NewClient(srv.URL, "test-token", "test-ws", false, nil), nil
		},
		RequireWorkspace: func(c *api.Client) error { return nil },
		RequireProject:   func() (string, error) { return "proj-uuid", nil },
		PaginationParams: func() api.PaginationParams { return api.PaginationParams{PerPage: 100} },
		Formatter:        func() output.Formatter { return output.New("json") },
		IsUUID:           func(s string) bool { return len(s) == 36 && s[8] == '-' },
	}

	specs := &ensureSpecs{
		create: &docs.EndpointSpec{
			Method:       "POST",
			PathTemplate: "/api/v1/workspaces/{workspace_slug}/projects/{project_id}/states/",
			Params: []docs.ParamSpec{
				{Name: "name", Location: docs.ParamBody, Type: "string"},
			},
		},
		list: &docs.EndpointSpec{
			Method:       "GET",
			PathTemplate: "/api/v1/workspaces/{workspace_slug}/projects/{project_id}/states/",
		},
	}

	// No flags set at all - should not panic on nil body map
	cmd := BuildEnsureCommand("state", specs, deps)
	cmd.SetArgs([]string{})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error for no flags, got nil")
	}
	if !contains(err.Error(), "match field") {
		t.Errorf("expected error about match field, got: %v", err)
	}
}

func TestEnsureWithRelations(t *testing.T) {
	createCalled := false
	moduleCalled := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "GET" && r.URL.Path == "/api/v1/workspaces/test-ws/projects/proj-uuid/work-items/":
			fmt.Fprint(w, `{"results": [], "next_page_results": false}`)
		case r.Method == "POST" && r.URL.Path == "/api/v1/workspaces/test-ws/projects/proj-uuid/work-items/":
			createCalled = true
			fmt.Fprint(w, `{"id": "new-issue-uuid", "name": "Test Issue"}`)
		case r.Method == "POST" && r.URL.Path == "/api/v1/workspaces/test-ws/projects/proj-uuid/modules/mod-uuid/module-issues/":
			moduleCalled = true
			fmt.Fprint(w, `{}`)
		default:
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprintf(w, `{"detail": "not found: %s %s"}`, r.Method, r.URL.Path)
		}
	}))
	defer srv.Close()

	quiet := true
	deps := &Deps{
		NewClient: func() (*api.Client, error) {
			return api.NewClient(srv.URL, "test-token", "test-ws", false, nil), nil
		},
		RequireWorkspace: func(c *api.Client) error { return nil },
		RequireProject:   func() (string, error) { return "proj-uuid", nil },
		PaginationParams: func() api.PaginationParams { return api.PaginationParams{PerPage: 100} },
		Formatter:        func() output.Formatter { return output.New("json") },
		IsUUID:           func(s string) bool { return len(s) == 36 && s[8] == '-' },
		FlagQuiet:        &quiet,
	}

	specs := &ensureSpecs{
		create: &docs.EndpointSpec{
			Method:       "POST",
			PathTemplate: "/api/v1/workspaces/{workspace_slug}/projects/{project_id}/work-items/",
			Params: []docs.ParamSpec{
				{Name: "name", Location: docs.ParamBody, Type: "string"},
				{Name: "module", Location: docs.ParamBody, Type: "string"},
			},
		},
		list: &docs.EndpointSpec{
			Method:       "GET",
			PathTemplate: "/api/v1/workspaces/{workspace_slug}/projects/{project_id}/work-items/",
		},
		update: &docs.EndpointSpec{
			Method:       "PATCH",
			PathTemplate: "/api/v1/workspaces/{workspace_slug}/projects/{project_id}/work-items/{work_item_id}/",
			Params: []docs.ParamSpec{
				{Name: "work_item_id", Location: docs.ParamPath, Type: "string"},
			},
		},
	}

	cmd := BuildEnsureCommand("issue", specs, deps)
	cmd.SetArgs([]string{"--name", "Test Issue", "--module", "mod-uuid"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !createCalled {
		t.Error("expected create to be called")
	}
	if !moduleCalled {
		t.Error("expected module attach to be called")
	}
}

func TestEnsureMultiPageMatch(t *testing.T) {
	page := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		page++
		switch page {
		case 1:
			fmt.Fprint(w, `{"results": [{"id": "a1", "name": "Alpha"}], "next_page_results": true, "next_cursor": "100:1:1"}`)
		case 2:
			fmt.Fprint(w, `{"results": [{"id": "b2", "name": "Target"}], "next_page_results": false}`)
		}
	}))
	defer srv.Close()

	client := api.NewClient(srv.URL, "test-token", "test-ws", false, nil)
	listURL := srv.URL + "/api/v1/workspaces/test-ws/projects/proj/items/"

	id, err := findMatchInList(context.Background(), client, listURL, "name", "Target", &Deps{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id != "b2" {
		t.Errorf("expected b2, got %s", id)
	}
}

func TestFindListSpec(t *testing.T) {
	t.Run("prefers GET without resource path params", func(t *testing.T) {
		specs := []docs.CachedSpec{
			{Spec: docs.EndpointSpec{
				Method:       "GET",
				EntryTitle:   "Get Cycle",
				PathTemplate: "/api/v1/workspaces/{workspace_slug}/projects/{project_id}/cycles/{cycle_id}/",
				Params: []docs.ParamSpec{
					{Name: "workspace_slug", Location: docs.ParamPath},
					{Name: "project_id", Location: docs.ParamPath},
					{Name: "cycle_id", Location: docs.ParamPath},
				},
			}},
			{Spec: docs.EndpointSpec{
				Method:       "GET",
				EntryTitle:   "List Cycles",
				PathTemplate: "/api/v1/workspaces/{workspace_slug}/projects/{project_id}/cycles/",
				Params: []docs.ParamSpec{
					{Name: "workspace_slug", Location: docs.ParamPath},
					{Name: "project_id", Location: docs.ParamPath},
				},
			}},
		}

		s := findListSpec(specs, "")
		if s == nil {
			t.Fatal("expected a spec")
		}
		if s.EntryTitle != "List Cycles" {
			t.Errorf("expected List Cycles, got %s", s.EntryTitle)
		}
	})

	t.Run("falls back to first GET if all have resource params", func(t *testing.T) {
		specs := []docs.CachedSpec{
			{Spec: docs.EndpointSpec{
				Method:     "GET",
				EntryTitle: "Get Thing",
				Params: []docs.ParamSpec{
					{Name: "thing_id", Location: docs.ParamPath},
				},
			}},
		}

		s := findListSpec(specs, "")
		if s == nil {
			t.Fatal("expected a spec")
		}
		if s.EntryTitle != "Get Thing" {
			t.Errorf("expected Get Thing, got %s", s.EntryTitle)
		}
	})

	t.Run("returns nil for no GET specs", func(t *testing.T) {
		specs := []docs.CachedSpec{
			{Spec: docs.EndpointSpec{Method: "POST", EntryTitle: "Create"}},
		}

		s := findListSpec(specs, "")
		if s != nil {
			t.Error("expected nil")
		}
	})
}

func TestHasResourcePathParam(t *testing.T) {
	t.Run("returns false for only workspace and project", func(t *testing.T) {
		spec := &docs.EndpointSpec{
			Params: []docs.ParamSpec{
				{Name: "workspace_slug", Location: docs.ParamPath},
				{Name: "project_id", Location: docs.ParamPath},
			},
		}
		if hasResourcePathParam(spec) {
			t.Error("expected false")
		}
	})

	t.Run("returns true for resource-specific param", func(t *testing.T) {
		spec := &docs.EndpointSpec{
			Params: []docs.ParamSpec{
				{Name: "workspace_slug", Location: docs.ParamPath},
				{Name: "project_id", Location: docs.ParamPath},
				{Name: "state_id", Location: docs.ParamPath},
			},
		}
		if !hasResourcePathParam(spec) {
			t.Error("expected true")
		}
	})

	t.Run("ignores body params", func(t *testing.T) {
		spec := &docs.EndpointSpec{
			Params: []docs.ParamSpec{
				{Name: "workspace_slug", Location: docs.ParamPath},
				{Name: "name", Location: docs.ParamBody},
			},
		}
		if hasResourcePathParam(spec) {
			t.Error("expected false - body params don't count")
		}
	})
}

func TestFindSpecByMethod(t *testing.T) {
	specs := []docs.CachedSpec{
		{Spec: docs.EndpointSpec{Method: "GET", EntryTitle: "List"}},
		{Spec: docs.EndpointSpec{Method: "POST", EntryTitle: "Create"}},
		{Spec: docs.EndpointSpec{Method: "PATCH", EntryTitle: "Update"}},
	}

	t.Run("finds GET", func(t *testing.T) {
		s := findSpecByMethod(specs, "GET")
		if s == nil || s.EntryTitle != "List" {
			t.Error("expected List spec")
		}
	})

	t.Run("finds POST", func(t *testing.T) {
		s := findSpecByMethod(specs, "POST")
		if s == nil || s.EntryTitle != "Create" {
			t.Error("expected Create spec")
		}
	})

	t.Run("returns nil for missing method", func(t *testing.T) {
		s := findSpecByMethod(specs, "DELETE")
		if s != nil {
			t.Error("expected nil for DELETE")
		}
	})
}

// contains is a helper for checking substrings in error messages.
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsSubstr(s, substr))
}

func containsSubstr(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

// pathSpec builds a cached spec whose path params are derived from the
// {placeholders} in path, as the docs parser produces them.
func pathSpec(method, title, path string) docs.CachedSpec {
	var params []docs.ParamSpec
	for rest := path; ; {
		i := strings.Index(rest, "{")
		if i < 0 {
			break
		}
		j := strings.Index(rest[i:], "}")
		params = append(params, docs.ParamSpec{Name: rest[i+1 : i+j], Location: docs.ParamPath})
		rest = rest[i+j+1:]
	}
	return docs.CachedSpec{Spec: docs.EndpointSpec{Method: method, EntryTitle: title, PathTemplate: path, Params: params}}
}

const projPrefix = "/api/v1/workspaces/{workspace_slug}/projects/{project_id}"

func TestFindEnsureSpecs_PathShape(t *testing.T) {
	tests := []struct {
		name                         string
		specs                        []docs.CachedSpec
		wantCreate, wantList, wantUp string
	}{
		{
			// Cache file-name order, as LoadTopicSpecs returns it.
			name: "cycle",
			specs: []docs.CachedSpec{
				pathSpec("POST", "Add Work Items", projPrefix+"/cycles/{cycle_id}/cycle-issues/"),
				pathSpec("POST", "Archive Cycle", projPrefix+"/cycles/{cycle_id}/archive/"),
				pathSpec("POST", "Create Cycle", projPrefix+"/cycles/"),
				pathSpec("DELETE", "Delete Cycle", projPrefix+"/cycles/{resource_id}/"),
				pathSpec("GET", "Get Cycle", projPrefix+"/cycles/{resource_id}/"),
				pathSpec("GET", "List Archived Cycles", projPrefix+"/archived-cycles/"),
				pathSpec("GET", "List Cycle Work Items", projPrefix+"/cycles/{cycle_id}/cycle-issues/"),
				pathSpec("GET", "List Cycles", projPrefix+"/cycles/"),
				pathSpec("POST", "Transfer Work Items", projPrefix+"/cycles/{cycle_id}/transfer-issues/"),
				pathSpec("PATCH", "Update Cycle", projPrefix+"/cycles/{resource_id}/"),
			},
			wantCreate: "Create Cycle", wantList: "List Cycles", wantUp: "Update Cycle",
		},
		{
			name: "module",
			specs: []docs.CachedSpec{
				pathSpec("POST", "Add Work Items", projPrefix+"/modules/{module_id}/module-issues/"),
				pathSpec("POST", "Archive Module", projPrefix+"/modules/{resource_id}/archive/"),
				pathSpec("POST", "Create Module", projPrefix+"/modules/"),
				pathSpec("GET", "Get Module", projPrefix+"/modules/{resource_id}/"),
				pathSpec("GET", "List Archived Modules", projPrefix+"/archived-modules/"),
				pathSpec("GET", "List Modules", projPrefix+"/modules/"),
				pathSpec("PATCH", "Update Module", projPrefix+"/modules/{resource_id}/"),
			},
			wantCreate: "Create Module", wantList: "List Modules", wantUp: "Update Module",
		},
		{
			name: "label unchanged",
			specs: []docs.CachedSpec{
				pathSpec("POST", "Create Label", projPrefix+"/labels/"),
				pathSpec("GET", "Get Label", projPrefix+"/labels/{label_id}/"),
				pathSpec("GET", "List Labels", projPrefix+"/labels/"),
				pathSpec("PATCH", "Update Label", projPrefix+"/labels/{label_id}/"),
			},
			wantCreate: "Create Label", wantList: "List Labels", wantUp: "Update Label",
		},
		{
			name: "issue skips search and sequence-id GETs",
			specs: []docs.CachedSpec{
				pathSpec("POST", "Create Work Item", projPrefix+"/work-items/"),
				pathSpec("GET", "Get by Sequence ID", "/api/v1/workspaces/{workspace_slug}/work-items/{project_identifier}-{issue_identifier}/"),
				pathSpec("GET", "Get Work Item", projPrefix+"/work-items/{resource_id}/"),
				pathSpec("GET", "List Work Items", projPrefix+"/work-items/"),
				pathSpec("GET", "Search Work Items", "/api/v1/workspaces/{workspace_slug}/work-items/search/"),
				pathSpec("PATCH", "Update Work Item", projPrefix+"/work-items/{resource_id}/"),
			},
			wantCreate: "Create Work Item", wantList: "List Work Items", wantUp: "Update Work Item",
		},
		{
			name: "update skips a nested PATCH that sorts first",
			specs: []docs.CachedSpec{
				pathSpec("PATCH", "Complete Upload", projPrefix+"/things/{thing_id}/uploads/{resource_id}/"),
				pathSpec("POST", "Create Thing", projPrefix+"/things/"),
				pathSpec("GET", "List Things", projPrefix+"/things/"),
				pathSpec("PATCH", "Update Thing", projPrefix+"/things/{resource_id}/"),
			},
			wantCreate: "Create Thing", wantList: "List Things", wantUp: "Update Thing",
		},
		{
			name: "falls back when nothing fits the pattern",
			specs: []docs.CachedSpec{
				pathSpec("POST", "Do Thing", projPrefix+"/things/{thing_id}/do/"),
				pathSpec("GET", "Get Thing", projPrefix+"/things/{thing_id}/"),
				pathSpec("PUT", "Replace Thing", projPrefix+"/other/{thing_id}/x/"),
			},
			wantCreate: "Do Thing", wantList: "Get Thing", wantUp: "Replace Thing",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := findEnsureSpecs("x", tt.specs)
			if got == nil {
				t.Fatal("expected ensure specs")
			}
			if got.create.EntryTitle != tt.wantCreate {
				t.Errorf("create = %q, want %q", got.create.EntryTitle, tt.wantCreate)
			}
			if got.list.EntryTitle != tt.wantList {
				t.Errorf("list = %q, want %q", got.list.EntryTitle, tt.wantList)
			}
			if got.update == nil || got.update.EntryTitle != tt.wantUp {
				t.Errorf("update = %v, want %q", got.update, tt.wantUp)
			}
		})
	}
}

func TestBuildEnsureCommand_CycleHasNameFlag(t *testing.T) {
	create := pathSpec("POST", "Create Cycle", projPrefix+"/cycles/")
	create.Spec.Params = append(create.Spec.Params, docs.ParamSpec{Name: "name", Type: "string", Location: docs.ParamBody})
	specs := []docs.CachedSpec{
		pathSpec("POST", "Add Work Items", projPrefix+"/cycles/{cycle_id}/cycle-issues/"),
		create,
		pathSpec("GET", "List Cycles", projPrefix+"/cycles/"),
	}
	es := findEnsureSpecs("cycle", specs)
	cmd := BuildEnsureCommand("cycle", es, &Deps{})
	if cmd.Flags().Lookup("name") == nil {
		t.Error("cycle ensure should have --name")
	}
	if cmd.Flags().Lookup("issues") != nil || cmd.Flags().Lookup("cycle-id") != nil {
		t.Error("cycle ensure should not carry add-work-items flags")
	}
}

func TestIsDetailPathOf(t *testing.T) {
	base := projPrefix + "/things/"
	tests := []struct {
		path string
		want bool
	}{
		{projPrefix + "/things/{resource_id}/", true},
		{projPrefix + "/things/{resource_id}", true},
		{projPrefix + "/things/{a}/{b}/", false},
		{projPrefix + "/things/{a}/x/", false},
		{projPrefix + "/things/", false},
		{projPrefix + "/other/{id}/", false},
		{projPrefix + "/things/x/", false},
	}
	for _, tt := range tests {
		if got := isDetailPathOf(tt.path, base); got != tt.want {
			t.Errorf("isDetailPathOf(%q) = %v, want %v", tt.path, got, tt.want)
		}
	}
}

func TestBuildEnsureURLs_SlugPlaceholder(t *testing.T) {
	client := api.NewClient("http://plane.test", "tok", "dev", false, nil)
	create := pathSpec("POST", "Create Thing", "/api/v1/workspaces/{slug}/things/").Spec
	update := pathSpec("PATCH", "Update Thing", "/api/v1/workspaces/{slug}/things/{resource_id}/").Spec

	got, _ := buildEnsureURL(client, &create, "")
	if want := "http://plane.test/api/v1/workspaces/dev/things/"; got != want {
		t.Errorf("create URL = %q, want %q", got, want)
	}
	got, _ = buildEnsureUpdateURL(client, &update, "abc", "")
	if want := "http://plane.test/api/v1/workspaces/dev/things/abc/"; got != want {
		t.Errorf("update URL = %q, want %q", got, want)
	}
}
