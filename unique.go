package janitor

import "strconv"

// Unique assigns distinct names in input order. Use a new zero value for
// each collection. A Unique must not be shared across concurrent calls.
type Unique struct {
	Case Case // Use the same style as the cleaner. Defaults to Snake.
	next map[string]int
}

// Next returns name if it is unused. Otherwise it appends the first
// available numeric suffix starting at 2, using the case's word separator.
// Generated names are also reserved.
func (u *Unique) Next(name string) string {
	if u.next == nil {
		u.next = make(map[string]int)
	}
	n := u.next[name]
	if n == 0 {
		u.next[name] = 2
		return name
	}
	prefix := name + u.Case.separator()
	if name == "" {
		prefix = "_"
		if u.Case == Kebab || u.Case == Lower {
			prefix = ""
		}
	}
	for {
		candidate := prefix + strconv.Itoa(n)
		n++
		if u.next[candidate] == 0 {
			u.next[name] = n
			u.next[candidate] = 2
			return candidate
		}
	}
}
