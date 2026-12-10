package docs_test

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"01.tomorrow-school.ai/git/amadiuly/forum/docs"
)

func document(t *testing.T) map[string]any {
	t.Helper()
	mux := http.NewServeMux()
	docs.RegisterRoutes(mux)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest("GET", "/openapi.json", nil))
	if response.Code != http.StatusOK || !strings.HasPrefix(response.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("specification not served as JSON: %d %s", response.Code, response.Header().Get("Content-Type"))
	}
	var spec map[string]any
	if err := json.Unmarshal(response.Body.Bytes(), &spec); err != nil {
		t.Fatal(err)
	}
	return spec
}

// Every explicit router operation must be documented, and no nonexistent route advertised.
func TestOpenAPIMatchesRoutes(t *testing.T) {
	spec := document(t)
	documented := map[string]bool{}
	operationIDs := map[string]bool{}
	for path, raw := range spec["paths"].(map[string]any) {
		for method, raw := range raw.(map[string]any) {
			switch method {
			case "get", "post", "put", "delete", "patch", "options", "head":
			default:
				continue
			}
			operation := raw.(map[string]any)
			id, _ := operation["operationId"].(string)
			if id == "" || operationIDs[id] {
				t.Fatalf("missing or duplicate operationId %q", id)
			}
			operationIDs[id] = true
			documented[strings.ToUpper(method)+" "+path] = true
		}
	}
	registered := map[string]bool{}
	for _, filename := range []string{"docs.go", "../internal/http/handler/routes.go"} {
		tree, err := parser.ParseFile(token.NewFileSet(), filename, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(tree, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok || len(call.Args) == 0 {
				return true
			}
			literal, ok := call.Args[0].(*ast.BasicLit)
			if !ok || literal.Kind != token.STRING {
				return true
			}
			pattern, err := strconv.Unquote(literal.Value)
			if err != nil {
				t.Fatal(err)
			}
			method, path, ok := strings.Cut(pattern, " ")
			if !ok || !strings.HasPrefix(path, "/") {
				return true
			}
			switch method {
			case "GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS", "HEAD":
			default:
				return true
			}
			path = strings.TrimSuffix(path, "{$}")
			registered[method+" "+path] = true
			return true
		})
	}
	for route := range registered {
		if !documented[route] {
			t.Errorf("route missing from OpenAPI: %s", route)
		}
	}
	for route := range documented {
		if !registered[route] {
			t.Errorf("OpenAPI advertises unregistered route: %s", route)
		}
	}
}

func TestOpenAPIReferencesAndSecurity(t *testing.T) {
	spec := document(t)
	if spec["openapi"] != "3.1.0" {
		t.Fatal("expected OpenAPI 3.1.0")
	}
	var walk func(any)
	walk = func(value any) {
		switch value := value.(type) {
		case map[string]any:
			if reference, ok := value["$ref"].(string); ok {
				if !strings.HasPrefix(reference, "#/") {
					t.Fatalf("unexpected external reference: %s", reference)
				}
				var target any = spec
				for _, segment := range strings.Split(strings.TrimPrefix(reference, "#/"), "/") {
					object, ok := target.(map[string]any)
					if !ok {
						t.Fatalf("invalid reference: %s", reference)
					}
					target, ok = object[segment]
					if !ok {
						t.Fatalf("unresolved reference: %s", reference)
					}
				}
			}
			for _, item := range value {
				walk(item)
			}
		case []any:
			for _, item := range value {
				walk(item)
			}
		}
	}
	walk(spec)
	components := spec["components"].(map[string]any)
	auth := components["securitySchemes"].(map[string]any)["sessionCookie"].(map[string]any)
	if auth["type"] != "apiKey" || auth["in"] != "cookie" || auth["name"] != "session_id" {
		t.Fatal("incorrect cookie authentication")
	}
	paths := spec["paths"].(map[string]any)
	for path, raw := range paths {
		for method, raw := range raw.(map[string]any) {
			if method != "post" && method != "put" && method != "delete" {
				continue
			}
			operation := raw.(map[string]any)
			if path != "/auth/register" && path != "/auth/login" {
				if override, ok := operation["security"]; ok && len(override.([]any)) == 0 {
					t.Errorf("protected operation marked public: %s %s", method, path)
				}
				if _, ok := operation["responses"].(map[string]any)["401"]; !ok {
					t.Errorf("protected operation lacks 401: %s %s", method, path)
				}
			}
		}
	}
}
