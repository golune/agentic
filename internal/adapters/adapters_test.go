package adapters

import "testing"

func TestArgs(t *testing.T) {
	if args, err := Args("crush", ""); err != nil || len(args) != 0 {
		t.Fatal(args, err)
	}
	if _, err := Args("crush", "x"); err == nil {
		t.Fatal("invented model flag")
	}
	if args, err := Args("kilo", "a/b"); err != nil || len(args) != 2 || args[1] != "a/b" {
		t.Fatal(args, err)
	}
}
