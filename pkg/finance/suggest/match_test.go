package suggest

import "testing"

func TestMatch(t *testing.T) {
	allowed := map[int64]bool{1: true, 2: true, 3: true}
	entries := []Entry{
		{Comment: "Padaria do Zé", CategoryId: 1, Time: 100},
		{Comment: "padaria do zé 12/03", CategoryId: 1, Time: 200},
		{Comment: "PADARIA DO ZÉ", CategoryId: 2, Time: 300},
		{Comment: "Uber", CategoryId: 2, Time: 100},
		{Comment: "Uber Eats", CategoryId: 3, Time: 200},
		{Comment: "Uber Eats", CategoryId: 3, Time: 300},
		{Comment: "Cinema", CategoryId: 9, Time: 100},
		{Comment: "Feira", CategoryId: 1, Time: 100},
		{Comment: "Feira", CategoryId: 2, Time: 200},
		{Comment: "Pé", CategoryId: 1, Time: 100},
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
