package camp

import (
	"github.com/gofiber/fiber/v3"
	"os"
	"regexp"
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
