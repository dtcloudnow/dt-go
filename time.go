package dtgo

import (
	"bytes"
	"encoding/json"
	"time"
)

// Time is the timestamp type of every dtgo response struct. The API sends
// timestamps without a timezone ("2026-07-08T10:35:17.781065"), which a plain
// time.Time cannot decode, and the decoder then leaves every later field zero.
// Time accepts the API's formats and embeds time.Time for the usual accessors.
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

// UnmarshalJSON decodes any of timeFormats. An empty, null or unknown value
// leaves the time zero without an error, so the rest of the struct still
// decodes; Raw keeps the value as sent.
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

// No String method on purpose: the promoted time.Time one keeps every printed
// timestamp as it was. Use .Raw for the value the API sent.
