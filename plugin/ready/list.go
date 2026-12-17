package ready

import (
	"slices"
	"sort"
	"strings"
	"sync"
)

// list is a structure that holds the plugins that signals readiness for this server block.
type list struct {
	sync.RWMutex
	// rs holds the readinesses by plugin name. A plugin has one for each server block it is used in.
	rs map[string][]Readiness

	// keepReadiness indicates whether the readiness status of plugins should be retained
	// after they have been confirmed as ready. When set to false, a readiness is dropped
	// once it is ready to conserve resources, assuming ready plugins don't need continuous
	// monitoring.
	keepReadiness bool
}

// Reset resets l
func (l *list) Reset() {
	l.Lock()
	defer l.Unlock()
	l.rs = nil
}

// Append adds a new readiness to l. It keeps the ones already added under the same name.
func (l *list) Append(r Readiness, name string) {
	l.Lock()
	defer l.Unlock()

	if l.rs == nil {
		l.rs = make(map[string][]Readiness)
	}
	l.rs[name] = append(l.rs[name], r)
}

// Ready return true when all plugins ready, if the returned value is false the string
// contains a comma separated list of plugins that are not ready.
func (l *list) Ready() (bool, string) {
	l.Lock()
	defer l.Unlock()
	ok := true
	s := []string{}
	for name, rs := range l.rs {
		var notReady bool
		if l.keepReadiness {
			notReady = slices.ContainsFunc(rs, func(r Readiness) bool { return !r.Ready() })
		} else {
			l.rs[name] = slices.DeleteFunc(rs, Readiness.Ready)
			notReady = len(l.rs[name]) > 0
		}
		if notReady {
			ok = false
			s = append(s, name)
		}
	}
	if ok {
		return true, ""
	}
	sort.Strings(s)
	return false, strings.Join(s, ",")
}
