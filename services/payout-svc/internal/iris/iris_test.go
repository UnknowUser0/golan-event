package iris

import (
	"encoding/json"
	"testing"
)

func TestAmountAndSignature(t *testing.T) {
	for in, want := range map[string]int64{`100000`: 100000, `"100000.00"`: 100000, `"250000"`: 250000} {
		var a Amount
		if err := json.Unmarshal([]byte(in), &a); err != nil || int64(a) != want {
			t.Fatalf("%s: %d %v", in, a, err)
		}
	}
	for _, in := range []string{`"100.50"`, `1.5`, `"abc"`} {
		var a Amount
		if json.Unmarshal([]byte(in), &a) == nil {
			t.Fatalf("%s: accepted a fraction or garbage", in)
		}
	}
	body := []byte(`{"reference_no":"r1","status":"completed"}`)
	sig := Sign(body, "k")
	if !Verify(body, "k", sig) || Verify(body, "other", sig) || Verify(append(body, ' '), "k", sig) {
		t.Fatal("signature check is wrong")
	}
}
