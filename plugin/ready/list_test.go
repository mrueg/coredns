package ready

import "testing"

type testReadiness struct{ ready bool }

func (r *testReadiness) Ready() bool { return r.ready }

// TestListSamePlugin checks that a plugin used in several server blocks is
// only ready once all its instances are, whatever order they were added in.
func TestListSamePlugin(t *testing.T) {
	for _, keep := range []bool{false, true} {
		for _, firstReady := range []bool{false, true} {
			a, b := &testReadiness{firstReady}, &testReadiness{!firstReady}
			l := &list{keepReadiness: keep}
			l.Append(a, "kubernetes")
			l.Append(b, "kubernetes")

			// The name is reported once, and asking again doesn't change the result.
			for range 2 {
				if ok, names := l.Ready(); ok || names != "kubernetes" {
					t.Errorf("keep=%t, firstReady=%t: expected kubernetes not to be ready, got %t, %q", keep, firstReady, ok, names)
				}
			}

			a.ready, b.ready = true, true
			if ok, names := l.Ready(); !ok || names != "" {
				t.Errorf("keep=%t, firstReady=%t: expected ready, got %t, %q", keep, firstReady, ok, names)
			}

			// Only continuous monitoring notices that a ready plugin no longer is.
			a.ready = false
			if ok, _ := l.Ready(); ok == keep {
				t.Errorf("keep=%t, firstReady=%t: expected ready to be %t after a plugin became unready", keep, firstReady, !keep)
			}
		}
	}
}

// TestListSeveralNotReady checks that a plugin with several unready instances is listed once.
func TestListSeveralNotReady(t *testing.T) {
	l := &list{}
	l.Append(&testReadiness{}, "nomad")
	l.Append(&testReadiness{}, "kubernetes")
	l.Append(&testReadiness{}, "kubernetes")
	if ok, names := l.Ready(); ok || names != "kubernetes,nomad" {
		t.Errorf("expected kubernetes,nomad not to be ready, got %t, %q", ok, names)
	}
}
