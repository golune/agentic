package utility

import (
	"os"
	"testing"
)

func TestLiveFreeKilo(t *testing.T) {
	if os.Getenv("AGENTIC_TEST_FREE_KILO") != "1" {
		t.Skip("opt in to free Kilo API")
	}
	s := Service{Sources: func() []Provider { return discover()[:1] }}
	c := Defaults()
	_, id, err := s.resolve(t.Context(), c)
	if err != nil {
		t.Fatal(err)
	}
	t.Log("free model", id)
	c.Auto = false
	c.Provider = "kilo"
	c.Model = id
	for _, task := range []Task{Enhance, Name} {
		text, err := s.Run(t.Context(), c, task, "please fix the bug where resizing the terminal drops the last line of chat. keep existing shortcuts.", "example")
		if err != nil {
			t.Fatal(err)
		}
		t.Log(text)
	}
}
