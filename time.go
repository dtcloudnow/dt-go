package dtgo

import (
	"bytes"
	"encoding/json"
	"time"
)

// Time is the timestamp type used by every dtgo response struct.
//
// It exists because the API emits timestamps without a timezone, e.g.
// "2026-07-08T10:35:17.781065". encoding/json only understands RFC 3339, so a
// plain time.Time field fails to unmarshal — and since Go's decoder stops at
// the first bad field, every field declared after it is silently left at its
// zero value. Wrapping the timestamp in a type that accepts the formats the API
// actually produces keeps the rest of the response intact.
//
// Time embeds time.Time, so the usual accessors (IsZero, Format, Before, ...)
// work directly on it.
type Time struct {
	time.Time

	// Raw is the timestamp exactly as it arrived, retained so an unrecognised
	// format can still be inspected by the caller. It is empty when the field
	// was absent or null.
	Raw string
}

// timeFormats are tried in order when decoding a timestamp. Layouts using
// ".999999999" also match values with fewer fractional digits, or none at all.
var timeFormats = []string{
	time.RFC3339Nano,                // with a Z or a numeric offset
	"2006-01-02T15:04:05.999999999", // no timezone — what cloud-web-api emits
	"2006-01-02 15:04:05.999999999", // same, space-separated
	"2006-01-02",
}

// UnmarshalJSON decodes any of the formats listed in timeFormats. An empty,
// null or unrecognised value leaves the timestamp zero and reports no error:
// failing here would abort the decode of the surrounding struct, which is the
// very problem this type was introduced to avoid. Raw always holds the original
// value so an unparsed timestamp is still visible.
func (t *Time) UnmarshalJSON(data []byte) error {
	if bytes.Equal(data, []byte("null")) {
		*t = Time{}
		return nil
	}

	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		// Not a JSON string. Leave the timestamp zero rather than breaking the
		// enclosing struct.
		*t = Time{Raw: string(data)}
		return nil
	}

	*t = Time{Raw: s}
	if s == "" {
		return nil
	}

	for _, format := range timeFormats {
		if parsed, err := time.Parse(format, s); err == nil {
			t.Time = parsed
			return nil
		}
	}

	return nil
}

// MarshalJSON emits RFC 3339 with nanosecond precision, or null for a zero
// timestamp.
func (t Time) MarshalJSON() ([]byte, error) {
	if t.IsZero() {
		return []byte("null"), nil
	}
	return json.Marshal(t.Format(time.RFC3339Nano))
}

// Deliberately no String method: the embedded time.Time's is promoted instead,
// so a Time renders exactly as a time.Time always did. Defining one here would
// silently change every %v and every table cell that prints a timestamp
// throughout dt-cli and the Terraform provider — a rendering change is not what
// this type is for. Use .Raw when you need the value the API actually sent.
