package dtgo

import (
	"encoding/json"
	"testing"
	"time"
)

func TestTimeUnmarshalJSON(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  time.Time
		raw   string
	}{
		{
			name:  "no timezone with microseconds (what the API emits)",
			input: `"2026-07-08T10:35:17.781065"`,
			want:  time.Date(2026, 7, 8, 10, 35, 17, 781065000, time.UTC),
			raw:   "2026-07-08T10:35:17.781065",
		},
		{
			name:  "no timezone, no fraction",
			input: `"2026-07-08T10:35:17"`,
			want:  time.Date(2026, 7, 8, 10, 35, 17, 0, time.UTC),
			raw:   "2026-07-08T10:35:17",
		},
		{
			name:  "space separated",
			input: `"2026-07-08 10:35:17.781065"`,
			want:  time.Date(2026, 7, 8, 10, 35, 17, 781065000, time.UTC),
			raw:   "2026-07-08 10:35:17.781065",
		},
		{
			name:  "RFC 3339 with Z",
			input: `"2026-07-08T10:35:17.781065Z"`,
			want:  time.Date(2026, 7, 8, 10, 35, 17, 781065000, time.UTC),
			raw:   "2026-07-08T10:35:17.781065Z",
		},
		{
			name:  "RFC 3339 with offset",
			input: `"2026-07-08T13:35:17+03:00"`,
			want:  time.Date(2026, 7, 8, 13, 35, 17, 0, time.FixedZone("", 3*60*60)),
			raw:   "2026-07-08T13:35:17+03:00",
		},
		{
			name:  "date only",
			input: `"2026-07-08"`,
			want:  time.Date(2026, 7, 8, 0, 0, 0, 0, time.UTC),
			raw:   "2026-07-08",
		},
		{
			name:  "null",
			input: `null`,
			want:  time.Time{},
			raw:   "",
		},
		{
			name:  "empty string",
			input: `""`,
			want:  time.Time{},
			raw:   "",
		},
		{
			name:  "unrecognised format is kept in Raw, not an error",
			input: `"08/07/2026"`,
			want:  time.Time{},
			raw:   "08/07/2026",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got Time
			if err := json.Unmarshal([]byte(tt.input), &got); err != nil {
				t.Fatalf("Unmarshal(%s) returned error %v, want nil", tt.input, err)
			}
			if !got.Equal(tt.want) {
				t.Errorf("Unmarshal(%s) = %v, want %v", tt.input, got.Time, tt.want)
			}
			if got.Raw != tt.raw {
				t.Errorf("Unmarshal(%s) Raw = %q, want %q", tt.input, got.Raw, tt.raw)
			}
		})
	}
}

func TestTimeMarshalJSON(t *testing.T) {
	stamp := Time{Time: time.Date(2026, 7, 8, 10, 35, 17, 781065000, time.UTC)}
	got, err := json.Marshal(stamp)
	if err != nil {
		t.Fatalf("Marshal returned error %v", err)
	}
	if want := `"2026-07-08T10:35:17.781065Z"`; string(got) != want {
		t.Errorf("Marshal = %s, want %s", got, want)
	}

	got, err = json.Marshal(Time{})
	if err != nil {
		t.Fatalf("Marshal(zero) returned error %v", err)
	}
	if want := "null"; string(got) != want {
		t.Errorf("Marshal(zero) = %s, want %s", got, want)
	}
}

// TestSSHKeyDetailsDecodesEveryField is the regression test for the bug this
// type was written for: with a plain time.Time, the decoder stopped at
// created_at and left user_id, deleted, id and updated_at at their zero values.
func TestSSHKeyDetailsDecodesEveryField(t *testing.T) {
	const payload = `{"keypair":{
		"name":"terraform-poc-demo",
		"public_key":"ssh-rsa AAAAB3Nz",
		"fingerprint":"c7:f0:0c:6d",
		"created_at":"2026-07-08T10:35:17.781065",
		"user_id":"82c57cfbb429442989a5695a2a9780f3",
		"deleted":false,
		"deleted_at":null,
		"id":9307,
		"updated_at":"2026-07-08T10:35:17.781065"
	}}`

	details, err := UnmarshalJSON[*GetSshKeyDetails](payload)
	if err != nil {
		t.Fatalf("UnmarshalJSON returned error %v, want nil", err)
	}

	key := details.Keypair
	if key.Name != "terraform-poc-demo" {
		t.Errorf("Name = %q, want %q", key.Name, "terraform-poc-demo")
	}
	if key.UserID != "82c57cfbb429442989a5695a2a9780f3" {
		t.Errorf("UserID = %q, want it populated (the field the old bug dropped)", key.UserID)
	}
	if key.Id != 9307 {
		t.Errorf("Id = %d, want 9307", key.Id)
	}
	want := time.Date(2026, 7, 8, 10, 35, 17, 781065000, time.UTC)
	if !key.CreatedAt.Equal(want) {
		t.Errorf("CreatedAt = %v, want %v", key.CreatedAt.Time, want)
	}
	if !key.UpdatedAt.Equal(want) {
		t.Errorf("UpdatedAt = %v, want %v", key.UpdatedAt.Time, want)
	}
	if !key.DeletedAt.IsZero() {
		t.Errorf("DeletedAt = %v, want the zero time for a null value", key.DeletedAt.Time)
	}
}
