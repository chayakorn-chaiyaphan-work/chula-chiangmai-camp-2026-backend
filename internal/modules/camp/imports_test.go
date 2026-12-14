package camp

import (
	"strings"
	"testing"
)

func TestCampCodes(t *testing.T) {
	for _, staff := range []bool{true, false} {
		for i := 0; i < 100; i++ {
			code, err := newCode(staff)
			if err != nil || !codePattern.MatchString(code) || strings.HasPrefix(code, "ST-") != staff {
				t.Fatal(code, err)
			}
		}
	}
	if _, field := parseRow("faculty_results", []string{"CC-00000"}); field != "code" {
		t.Fatal("invalid code accepted")
	}
}
