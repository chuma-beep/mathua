package topology

import (
	"strconv"
	"strings"
	"testing"
)

// The first item used to restate that an n-dimensional ball has dimension n.
// It now asks for the dimension of the boundary, which is the object the proof
// rules out retracting onto, and the last item names the open-disk map.
func TestBrouwerItemsCarryContent(t *testing.T) {
	for i := 0; i < 100; i++ {
		p := w7Brouwer(1)
		n, err := strconv.Atoi(p.Facts["n"])
		if err != nil {
			t.Fatalf("missing n fact: %v", err)
		}
		if n < 2 {
			t.Fatalf("dimension %d is outside the drawn range", n)
		}
		if p.Answer != strconv.Itoa(n-1) {
			t.Fatalf("boundary of D^%d is S^%d, dimension %d, got answer %s", n, n-1, n-1, p.Answer)
		}
		if !strings.Contains(p.Question, "boundary") {
			t.Fatalf("first item no longer asks about the boundary: %q", p.Question)
		}
	}

	p := w7Brouwer(3)
	if p.Answer != "0" {
		t.Fatalf("the open-disk map has no fixed point, got answer %s", p.Answer)
	}
	if !strings.Contains(p.Question, "e_1") {
		t.Fatalf("the open-disk counterexample should name the map explicitly: %q", p.Question)
	}
	if !strings.Contains(p.Explanation, "boundary") {
		t.Fatalf("the explanation should say the fixed point lies on the boundary: %q", p.Explanation)
	}
}
