package camp

import (
	"regexp"
	"strings"
)

var thaiNumber = regexp.MustCompile(`^0([23457][0-9]{7}|[689][0-9]{8})$`)

func normalizePhone(raw string) (string, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", true
	}
	n := strings.NewReplacer(" ", "", "-", "", "(", "", ")", "").Replace(raw)
	if strings.HasPrefix(n, "+66") {
		n = "0" + n[3:]
	}
	return n, thaiNumber.MatchString(n)
}
