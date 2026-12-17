package camp

import (
	"os"
	"strings"
	"testing"
)

func TestLocalCleanCSV(t *testing.T) {
	if os.Getenv("CHECK_LOCAL_ROSTER") != "1" {
		t.Skip("requires local roster files")
	}
	for _, k := range []string{"groups", "staff", "participants"} {
		f, e := os.Open("../../../rawfile/cleaned/" + k + ".csv")
		if e != nil {
			t.Fatal(k)
		}
		rows, e := readImportRows(f, k+".csv")
		f.Close()
		if e != nil || len(rows) == 0 || strings.Join(rows[0], " ") != strings.Join(columns(k), " ") {
			t.Fatal(k, "header")
		}
		for i, row := range rows[1:] {
			if _, bad := parseRow(k, row); bad != "" {
				t.Fatal(k, i+2, bad)
			}
		}
		t.Log(k, len(rows)-1)
	}
}
