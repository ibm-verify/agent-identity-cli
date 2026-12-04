package registryconfig

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/ibm-verify/agent-identity-cli/internal/client/platform"
	"github.com/ibm-verify/agent-identity-cli/internal/input"
	"github.com/ibm-verify/agent-identity-cli/internal/resource"
)

const configJSON = `{"ownerValidation":{"enforcement":"strict","serverConnection":"corp-ldap","searchType":"user_by_value"}}`

func TestTagsMatch(t *testing.T) {
	seen := map[reflect.Type]bool{}
	var check func(reflect.Type)
	check = func(typ reflect.Type) {
		for typ.Kind() == reflect.Pointer || typ.Kind() == reflect.Slice {
			typ = typ.Elem()
		}
		if typ.Kind() != reflect.Struct || seen[typ] {
			return
		}
		seen[typ] = true
		for i := range typ.NumField() {
			f := typ.Field(i)
			if !f.IsExported() {
				continue
			}
			j, y := f.Tag.Get("json"), f.Tag.Get("yaml")
			if j == "" || j != y {
				t.Errorf("%s.%s: json tag %q and yaml tag %q must be the same", typ.Name(), f.Name, j, y)
			}
			check(f.Type)
		}
	}
	for _, typ := range []reflect.Type{
		reflect.TypeFor[platform.RegistryConfig](),
		reflect.TypeFor[platform.Error](),
	} {
		check(typ)
	}
}

func TestTemplateDecodesInBothFormats(t *testing.T) {
	r := Resource()

	var got []*platform.RegistryConfig
	for _, format := range []string{"yaml", "json"} {
		b, err := r.Template(format)
		if err != nil {
			t.Fatal(err)
		}
		v, err := input.Decode[platform.RegistryConfig](&input.Data{Bytes: b})
		if err != nil {
			t.Fatalf("%s: %v", format, err)
		}
		got = append(got, v)
	}
	if !reflect.DeepEqual(got[0], got[1]) {
		a, _ := json.Marshal(got[0])
		b, _ := json.Marshal(got[1])
		t.Errorf("yaml and json differ:\n%s\n%s", a, b)
	}
	ov := got[0].OwnerValidation
	if ov == nil || ov.Enforcement == nil || ov.ServerConnection == "" || ov.SearchType == "" {
		t.Errorf("the template should show every property: %+v", got[0])
	}
	b, _ := r.Template("yaml")
	if !strings.Contains(string(b), "# ") {
		t.Error("the yaml template should explain each property")
	}
}

func TestResourceOffersConfiguredVerbs(t *testing.T) {
	r := Resource()
	if r.Get == nil || r.Create == nil || r.Replace == nil || r.Delete == nil {
		t.Errorf("registry-config is missing a verb: %+v", r)
	}
	if r.Patch != nil || r.Test != nil {
		t.Error("registry-config must not offer patch or test, since the API has neither")
	}
	if r.List != nil || r.Find != nil {
		t.Error("registry-config is a singleton: it has no list and nothing to find by name")
	}
	if !r.Singleton {
		t.Error("registry-config must be a singleton")
	}
	if r.Name != "registry-config" || r.Singular != "registry-config" || !reflect.DeepEqual(r.Aliases, []string{"registry_config", "registry"}) {
		t.Errorf("names: %q %q %v", r.Name, r.Singular, r.Aliases)
	}
}

type call struct {
	Method string
	Path   string
	Auth   string
	Type   string
	Body   map[string]any
}

func mock(t *testing.T, h func(c call) (int, http.Header, string)) (resource.Conn, *[]call) {
	t.Helper()
	var calls []call
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c := call{Method: r.Method, Path: r.URL.Path, Auth: r.Header.Get("Authorization"), Type: r.Header.Get("Content-Type")}
		if b, _ := io.ReadAll(r.Body); len(b) > 0 {
			_ = json.Unmarshal(b, &c.Body)
		}
		status, headers, body := h(c)
		calls = append(calls, c)
		for k, vs := range headers {
			for _, v := range vs {
				w.Header().Add(k, v)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)
	return resource.Conn{Server: srv.URL, Token: "tok"}, &calls
}

func parse(t *testing.T, r *resource.Resource, text string) *resource.Payload {
	t.Helper()
	p, err := r.Parse(&input.Data{Bytes: []byte(text)})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

const payload = "ownerValidation:\n  serverConnection: corp-ldap\n  searchType: user_by_value\n"

func TestGetSendsNoIDAndReturnsTheConfig(t *testing.T) {
	r := Resource()
	conn, calls := mock(t, func(call) (int, http.Header, string) { return http.StatusOK, nil, configJSON })

	obj, err := r.Get(t.Context(), conn, "")
	if err != nil {
		t.Fatal(err)
	}
	c := (*calls)[0]
	if c.Method != http.MethodGet || c.Path != "/v1.0/config/registry" || c.Auth != "Bearer tok" {
		t.Errorf("request: %+v", c)
	}
	cfg := obj.Value.(*platform.RegistryConfig)
	if ov := cfg.OwnerValidation; ov == nil || ov.ServerConnection != "corp-ldap" || ov.SearchType != "user_by_value" ||
		ov.Enforcement == nil || *ov.Enforcement != platform.Strict {
		t.Errorf("config: %+v", cfg.OwnerValidation)
	}
	if obj.ID != "" || obj.Name != "" {
		t.Errorf("a singleton has no ID or name: %+v", obj)
	}
}

func TestCreatePostsTheBody(t *testing.T) {
	r := Resource()
	conn, calls := mock(t, func(call) (int, http.Header, string) {
		return http.StatusCreated, http.Header{"Location": {"/v1.0/config/registry"}}, configJSON
	})

	obj, err := r.Create(t.Context(), conn, parse(t, r, payload))
	if err != nil {
		t.Fatal(err)
	}
	c := (*calls)[0]
	if c.Method != http.MethodPost || c.Path != "/v1.0/config/registry" || c.Type != "application/json" {
		t.Errorf("request: %+v", c)
	}
	ov, _ := c.Body["ownerValidation"].(map[string]any)
	if ov["serverConnection"] != "corp-ldap" || ov["searchType"] != "user_by_value" {
		t.Errorf("body: %v", c.Body)
	}
	// enforcement was not written, so it is not sent and the server defaults it.
	if _, ok := ov["enforcement"]; ok {
		t.Errorf("enforcement must not be sent when it was not given: %v", ov)
	}
	if obj.Value.(*platform.RegistryConfig).OwnerValidation == nil {
		t.Error("the stored config is returned")
	}
}

func TestReplacePutsTheBody(t *testing.T) {
	r := Resource()
	conn, calls := mock(t, func(call) (int, http.Header, string) { return http.StatusOK, nil, configJSON })

	text := "ownerValidation:\n  enforcement: warn\n  serverConnection: corp-ldap\n  searchType: user_by_value\n"
	if _, err := r.Replace(t.Context(), conn, "", parse(t, r, text)); err != nil {
		t.Fatal(err)
	}
	c := (*calls)[0]
	if c.Method != http.MethodPut || c.Path != "/v1.0/config/registry" {
		t.Errorf("request: %+v", c)
	}
	if ov, _ := c.Body["ownerValidation"].(map[string]any); ov["enforcement"] != "warn" {
		t.Errorf("body: %v", c.Body)
	}
}

// The output of get is valid input for replace and create.
func TestOutputOfGetRoundTrips(t *testing.T) {
	r := Resource()
	conn, calls := mock(t, func(call) (int, http.Header, string) { return http.StatusOK, nil, configJSON })
	obj, err := r.Get(t.Context(), conn, "")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(obj.Value)
	if _, err := r.Replace(t.Context(), conn, "", parse(t, r, string(b))); err != nil {
		t.Fatal(err)
	}
	var want map[string]any
	_ = json.Unmarshal([]byte(configJSON), &want)
	if sent := (*calls)[1].Body; !reflect.DeepEqual(sent, want) {
		t.Errorf("sent %v, want %v", sent, want)
	}
}

func TestDeleteSendsDelete(t *testing.T) {
	r := Resource()
	conn, calls := mock(t, func(call) (int, http.Header, string) { return http.StatusNoContent, nil, "" })

	if err := r.Delete(t.Context(), conn, ""); err != nil {
		t.Fatal(err)
	}
	if c := (*calls)[0]; c.Method != http.MethodDelete || c.Path != "/v1.0/config/registry" {
		t.Errorf("request: %+v", c)
	}
}

func TestServerErrors(t *testing.T) {
	r := Resource()
	get := func(c resource.Conn) error { _, err := r.Get(t.Context(), c, ""); return err }
	create := func(c resource.Conn) error { _, err := r.Create(t.Context(), c, parse(t, r, payload)); return err }
	replace := func(c resource.Conn) error { _, err := r.Replace(t.Context(), c, "", parse(t, r, payload)); return err }
	remove := func(c resource.Conn) error { return r.Delete(t.Context(), c, "") }

	tests := []struct {
		name   string
		status int
		body   string
		act    func(resource.Conn) error
		want   error
		text   string
	}{
		{"get 404 means not set", 404, `{"error":"not_found","error_description":"registry configuration has not been set"}`, get, resource.ErrNotFound, "has not been set"},
		{"delete 404 means not set", 404, `{"error":"not_found"}`, remove, resource.ErrNotFound, "has not been set"},
		{"401", 401, ``, get, resource.ErrUnauthorized, ""},
		{"create 409 is shown as received", 409, `{"error":"already_exists","error_description":"registry configuration already exists; use PUT to replace it"}`, create, nil,
			"already_exists: registry configuration already exists; use PUT to replace it"},
		{"create 400 is shown as received", 400, `{"error":"invalid_request","error_description":"ownerValidation.serverConnection \"corp-ldap\" does not exist"}`, create, nil,
			`ownerValidation.serverConnection "corp-ldap" does not exist`},
		{"replace 400", 400, `{"error":"invalid_request","error_description":"ownerValidation.enforcement must be \"strict\" or \"warn\""}`, replace, nil, "invalid_request"},
		{"500", 500, `{"error":"internal_error","error_description":"internal server error"}`, get, nil, "internal_error"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			conn, _ := mock(t, func(call) (int, http.Header, string) { return tc.status, nil, tc.body })
			err := tc.act(conn)
			if err == nil {
				t.Fatal("expected an error")
			}
			if tc.want != nil && !errors.Is(err, tc.want) {
				t.Errorf("error %v is not %v", err, tc.want)
			}
			if !strings.Contains(err.Error(), tc.text) {
				t.Errorf("error %q does not contain %q", err, tc.text)
			}
		})
	}
}

// {} is a valid document: the server then keeps no section, and owners are not validated.
func TestEmptyDocumentIsAllowed(t *testing.T) {
	r := Resource()
	conn, calls := mock(t, func(call) (int, http.Header, string) { return http.StatusOK, nil, `{}` })
	if _, err := r.Replace(t.Context(), conn, "", parse(t, r, "{}")); err != nil {
		t.Fatal(err)
	}
	if len((*calls)[0].Body) != 0 {
		t.Errorf("body: %v", (*calls)[0].Body)
	}
}
