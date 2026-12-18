package organizer

import "testing"

func TestValidPartner(t *testing.T) {
	for _, c := range []struct {
		name, logo, site string
		ok               bool
	}{
		{"Bank Contoh", "m1", "https://contoh.id", true},
		{"Bank Contoh", "m1", "", true},
		{"B", "m1", "", false},
		{"Bank Contoh", "", "", false},
		{"Bank Contoh", "m1", "javascript:alert(1)", false},
		{"Bank Contoh", "m1", "ftp://contoh.id", false},
	} {
		if _, _, _, err := validPartner(c.name, c.logo, c.site); (err == nil) != c.ok {
			t.Errorf("%+v: err=%v", c, err)
		}
	}
}
