// Package audit names the actions written to audit_log and holds the pure
// helpers around them. Firing changes are not here: they already have their
// own trail in firing_events, and the admin activity feed shows both.
package audit

import (
	"encoding/json"
	"reflect"
	"strings"
)

// Actions written to audit_log.action, as "<area>.<verb>".
const (
	SignIn        = "auth.sign_in"
	SignInRefused = "auth.sign_in_refused" // not in the guild/workspace, Slack guest, …
	SignOut       = "auth.sign_out"

	UserAdminGranted = "user.admin_granted"
	UserAdminRevoked = "user.admin_revoked"
	UserSignedOut    = "user.signed_out" // an admin ended someone's sessions

	SettingsUpdated = "settings.updated"

	KilnCreated = "kiln.created"
	KilnUpdated = "kiln.updated"

	ProfileCreated     = "profile.created"
	ProfileUpdated     = "profile.updated"
	ProfileDeactivated = "profile.deactivated"

	BlackoutCreated = "blackout.created"
	BlackoutDeleted = "blackout.deleted"

	// The hourly membership re-check (source = system).
	MemberKilnMasterChanged = "member.kiln_master_changed"
	MemberSignedOut         = "member.signed_out"
)

// Target types written to audit_log.target_type.
const (
	TargetUser     = "user"
	TargetSettings = "settings"
	TargetKiln     = "kiln"
	TargetProfile  = "profile"
	TargetBlackout = "blackout"
)

// Activity feed categories (the ?category= filter on /api/admin/activity).
const (
	CategoryFiring = "firing" // firing_events
	CategoryAuth   = "auth"   // sign-ins and sign-outs
	CategoryAdmin  = "admin"  // people, settings, kilns, profiles, blackouts
	CategorySystem = "system" // anything automatic, from either table
)

// ValidCategory reports whether c is a known filter value ("" means all).
func ValidCategory(c string) bool {
	switch c {
	case "", CategoryFiring, CategoryAuth, CategoryAdmin, CategorySystem:
		return true
	}
	return false
}

// Category is the feed category of an audit_log row. It must match the CASE
// in ListAuditActivity.
func Category(action string, system bool) string {
	switch {
	case system:
		return CategorySystem
	case strings.HasPrefix(action, "auth."):
		return CategoryAuth
	default:
		return CategoryAdmin
	}
}

// Change is one field's value before and after an edit.
type Change struct {
	Field string `json:"field"`
	From  any    `json:"from"`
	To    any    `json:"to"`
}

// Diff compares two values of the same struct type field by field and returns
// the fields that differ, named by their json tags, in declaration order.
// Pointers are compared by what they point to. Fields tagged "-" or named
// "id" are skipped.
func Diff(before, after any) []Change {
	b, a := reflect.ValueOf(before), reflect.ValueOf(after)
	if b.Type() != a.Type() || b.Kind() != reflect.Struct {
		panic("audit.Diff: want two values of the same struct type")
	}
	var out []Change
	t := b.Type()
	for i := range t.NumField() {
		sf := t.Field(i)
		if !sf.IsExported() {
			continue
		}
		name := sf.Name
		if tag, _, _ := strings.Cut(sf.Tag.Get("json"), ","); tag == "-" {
			continue
		} else if tag != "" {
			name = tag
		}
		if name == "id" {
			continue
		}
		bv, av := b.Field(i).Interface(), a.Field(i).Interface()
		if reflect.DeepEqual(bv, av) {
			continue
		}
		out = append(out, Change{Field: name, From: deref(b.Field(i)), To: deref(a.Field(i))})
	}
	return out
}

func deref(v reflect.Value) any {
	for v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return nil
		}
		v = v.Elem()
	}
	return v.Interface()
}

// Fields lists the changed field names in a readable form for a summary line,
// e.g. "min notice hours, cones".
func Fields(changes []Change) string {
	names := make([]string, len(changes))
	for i, c := range changes {
		names[i] = strings.ReplaceAll(c.Field, "_", " ")
	}
	return strings.Join(names, ", ")
}

// Changes wraps a diff for audit_log.details.
func Changes(changes []Change) map[string]any {
	return map[string]any{"changes": changes}
}

// Details marshals v for audit_log.details; nil becomes {}.
func Details(v any) (json.RawMessage, error) {
	if v == nil {
		return json.RawMessage(`{}`), nil
	}
	return json.Marshal(v)
}
