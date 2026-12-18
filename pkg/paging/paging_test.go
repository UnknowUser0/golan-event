package paging

import "testing"

func TestParseAndNext(t *testing.T) {
	if l, o := Parse("", 0, 100, 100); l != 100 || o != 0 {
		t.Fatalf("defaults: %d %d", l, o)
	}
	if l, o := Parse("40", 500, 100, 100); l != 100 || o != 40 {
		t.Fatalf("cap: %d %d", l, o)
	}
	if _, o := Parse("-3", 10, 100, 100); o != 0 {
		t.Fatal("negative token must restart")
	}
	if _, o := Parse("abc", 10, 100, 100); o != 0 {
		t.Fatal("garbage token must restart")
	}
	if Next(0, 10, 10) != "" || Next(0, 10, 11) != "10" || Next(20, 10, 11) != "30" {
		t.Fatal("next token")
	}
}
