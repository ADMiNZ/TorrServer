package waf

import "testing"

func TestLocalBylampaCompatibility(t *testing.T) {
	for _, host := range []string{"bylampa.online", "mirror.bylampa.online"} {
		if hostMatchesBlocked(host, defaultBlockedReferers) {
			t.Fatalf("%s is still blocked", host)
		}
	}
	if !hostMatchesBlocked("bylampa.online", mergeReferers(defaultBlockedReferers, []string{"bylampa.online"})) {
		t.Fatal("explicit user block must still work")
	}
}
