package dtgo

import "testing"

func TestUpdateSnapshotParamsMarshal(t *testing.T) {
	cases := []struct {
		name string
		in   UpdateSnapshotParams
		want string
	}{
		{"name only", UpdateSnapshotParams{Name: "a"}, `{"name":"a"}`},
		{"both", UpdateSnapshotParams{Name: "a", Description: "d"}, `{"description":"d","name":"a"}`},
		{"clear", UpdateSnapshotParams{Name: "a", ClearDescription: true}, `{"description":null,"name":"a"}`},
		{"clear loses to a real description", UpdateSnapshotParams{Description: "d", ClearDescription: true}, `{"description":"d"}`},
		{"empty", UpdateSnapshotParams{}, `{}`},
	}
	for _, c := range cases {
		got, err := c.in.MarshalJSON()
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if string(got) != c.want {
			t.Errorf("%s: got %s want %s", c.name, got, c.want)
		}
	}
}
