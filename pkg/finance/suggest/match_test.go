package suggest

import "testing"

func TestMatch(t *testing.T) {
	allowed := map[int64]bool{1: true, 2: true, 3: true}
	entries := []Entry{
		{"Padaria do Zé", 1, 100},
		{"padaria do zé 12/03", 1, 200},
		{"PADARIA DO ZÉ", 2, 300},
		{"Uber", 2, 100},
		{"Uber Eats", 3, 200},
		{"Uber Eats", 3, 300},
		{"Cinema", 9, 100},
		{"Feira", 1, 100},
		{"Feira", 2, 200},
		{"Pé", 1, 100},
	}

	cases := []struct {
		comment string
		want    int64
	}{
		{"Padaria do Zé", 1},
		{"padaria", 1},
		{"uber", 2},
		{"uber eats", 3},
		{"uber eats jantar", 3},
		{"cinema", 0},
		{"feira", 2},
		{"ub", 0},
		{"pé de moleque", 0},
		{"", 0},
		{"farmacia", 0},
	}

	for _, c := range cases {
		got, ok := Match(c.comment, entries, allowed)
		if got != c.want || ok != (c.want != 0) {
			t.Errorf("%q: got %d %v, want %d", c.comment, got, ok, c.want)
		}
	}
}
