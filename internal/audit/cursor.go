package audit

import (
	"cmp"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Feed row kinds: which table an activity row came from.
const (
	KindFiring = "firing" // firing_events
	KindAudit  = "audit"  // audit_log
)

// Cursor is a position in the activity feed, which runs newest first ordered
// by (At, Kind, ID) descending. Rows written in one transaction share a
// timestamp, so the kind and id keep page boundaries exact.
type Cursor struct {
	At   time.Time
	Kind string
	ID   int64
}

// Compare orders cursors newest first: it returns -1 when a comes before b in
// the feed.
func Compare(a, b Cursor) int {
	if c := b.At.Compare(a.At); c != 0 {
		return c
	}
	if c := cmp.Compare(b.Kind, a.Kind); c != 0 {
		return c
	}
	return cmp.Compare(b.ID, a.ID)
}

// String encodes the cursor for the ?before= query parameter. Postgres keeps
// microseconds, so UnixMicro round-trips exactly.
func (c Cursor) String() string {
	return fmt.Sprintf("%d.%s.%d", c.At.UnixMicro(), c.Kind, c.ID)
}

var errBadCursor = errors.New("invalid cursor")

// ParseCursor reverses Cursor.String.
func ParseCursor(s string) (Cursor, error) {
	parts := strings.Split(s, ".")
	if len(parts) != 3 || (parts[1] != KindFiring && parts[1] != KindAudit) {
		return Cursor{}, errBadCursor
	}
	us, err1 := strconv.ParseInt(parts[0], 10, 64)
	id, err2 := strconv.ParseInt(parts[2], 10, 64)
	if err1 != nil || err2 != nil || id <= 0 {
		return Cursor{}, errBadCursor
	}
	return Cursor{At: time.UnixMicro(us).UTC(), Kind: parts[1], ID: id}, nil
}
