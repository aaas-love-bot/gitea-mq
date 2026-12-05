package gitea

import "testing"

func TestAutomergeActor(t *testing.T) {
	sched := func(login string) TimelineComment {
		return TimelineComment{Type: commentTypeAutomergeScheduled, User: &User{Login: login}}
	}
	cancel := TimelineComment{Type: commentTypeAutomergeCancelled}

	cases := []struct {
		name string
		tl   []TimelineComment
		want string
	}{
		{"empty", nil, ""},
		{"scheduled", []TimelineComment{sched("coordinator")}, "coordinator"},
		{"latest wins", []TimelineComment{sched("a"), cancel, sched("b")}, "b"},
		{"cancelled", []TimelineComment{sched("a"), cancel}, ""},
		{"no user", []TimelineComment{{Type: commentTypeAutomergeScheduled}}, ""},
	}
	for _, c := range cases {
		if got := AutomergeActor(c.tl); got != c.want {
			t.Errorf("%s: got %q want %q", c.name, got, c.want)
		}
	}
}
