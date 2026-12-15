package camp

import (
	"github.com/gofiber/fiber/v3"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestCampRouteCoverage(t *testing.T) {
	doc, err := os.ReadFile("../../../docs/design/API_REFERENCE.md")
	if err != nil {
		t.Fatal(err)
	}
	app := fiber.New()
	api := API{}
	api.Register(app.Group(""), app.Group("/admin"))
	paths := map[string]bool{}
	param := regexp.MustCompile(":[a-zA-Z0-9_]+|[{][^}]+[}]")
	for _, r := range app.GetRoutes(true) {
		paths[r.Method+" "+param.ReplaceAllString(r.Path, ":id")] = true
	}
	ops := regexp.MustCompile("(?m)^### `((GET|POST|PATCH|DELETE|PUT) /[^`]+)`").FindAllStringSubmatch(string(doc), -1)
	if file := os.Getenv("FRONTEND_OPENAPI"); file != "" {
		spec, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		seen := map[string]bool{}
		var path string
		for _, line := range strings.Split(strings.ReplaceAll(string(spec), "\r", ""), "\n") {
			if strings.HasPrefix(line, "  /") {
				path = strings.TrimSuffix(strings.TrimSpace(line), ":")
			}
			line, _, _ = strings.Cut(line, ": ")
			line = strings.TrimSuffix(line, ":") + ":"
			switch line {
			case "    get:", "    post:", "    put:", "    patch:", "    delete:":
				seen[strings.ToUpper(strings.TrimSpace(strings.TrimSuffix(line, ":")))+" "+path] = true
			}
		}
		for _, op := range ops {
			if !seen[op[1]] {
				t.Errorf("frontend missing %s", op[1])
			}
			delete(seen, op[1])
		}
		for op := range seen {
			t.Errorf("undocumented frontend operation %s", op)
		}
	}
	if len(ops) < 84 {
		t.Fatal(len(ops))
	}
	for _, op := range ops {
		switch op[1] {
		case "POST /auth/line", "POST /auth/logout":
			continue // wired in cmd/api
		}
		if !paths[param.ReplaceAllString(op[1], ":id")] {
			t.Error(op[1])
		}
	}
}
