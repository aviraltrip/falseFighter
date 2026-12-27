package differ

import (
	"testing"

	"github.com/msakhraoui/falseFighter/internal/record"
)

func TestDiff(t *testing.T) {
	base := &record.Record{
		Path:   "/etc/passwd",
		SHA256: "aaa",
		Mode:   0o644,
		UID:    0,
		GID:    0,
	}

	cloneWith := func(mutate func(*record.Record)) *record.Record {
		r := *base
		mutate(&r)
		return &r
	}

	currCreated := &record.Record{
		Path:   "/etc/shadow",
		SHA256: "bbb",
		Mode:   0o600,
		UID:    0,
		GID:    0,
	}

	currDiffHash := cloneWith(func(r *record.Record) {
		r.SHA256 = "bbb"
	})
	currDiffMode := cloneWith(func(r *record.Record) {
		r.Mode = 0o600
	})
	currDiffUID := cloneWith(func(r *record.Record) {
		r.UID = 1000
	})
	currDiffGID := cloneWith(func(r *record.Record) {
		r.GID = 1000
	})
	currIdentical := cloneWith(func(r *record.Record) {})
	currDiffHashAndMode := cloneWith(func(r *record.Record) {
		r.SHA256 = "bbb"
		r.Mode = 0o600
	})

	tests := []struct {
		name string
		base *record.Record
		curr *record.Record
		want *Change
	}{
		{
			name: "both nil",
			base: nil,
			curr: nil,
			want: nil,
		},
		{
			name: "no baseline record",
			base: nil,
			curr: currCreated,
			want: &Change{Type: Created, Path: currCreated.Path, New: currCreated},
		},
		{
			name: "no current record",
			base: base,
			curr: nil,
			want: &Change{Type: Deleted, Path: base.Path, Old: base},
		},
		{
			name: "different hash",
			base: base,
			curr: currDiffHash,
			want: &Change{Type: Modified, Path: base.Path, Old: base, New: currDiffHash},
		},
		{
			name: "same hash different mode",
			base: base,
			curr: currDiffMode,
			want: &Change{Type: Metadata, Path: base.Path, Old: base, New: currDiffMode},
		},
		{
			name: "same hash different UID",
			base: base,
			curr: currDiffUID,
			want: &Change{Type: Metadata, Path: base.Path, Old: base, New: currDiffUID},
		},
		{
			name: "same hash different GID",
			base: base,
			curr: currDiffGID,
			want: &Change{Type: Metadata, Path: base.Path, Old: base, New: currDiffGID},
		},
		{
			name: "identical records",
			base: base,
			curr: currIdentical,
			want: nil,
		},
		{
			name: "different hash and mode",
			base: base,
			curr: currDiffHashAndMode,
			want: &Change{Type: Modified, Path: base.Path, Old: base, New: currDiffHashAndMode},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Diff(tc.base, tc.curr)
			if tc.want == nil {
				if got != nil {
					t.Fatalf("Diff() = %+v, want nil", got)
				}
				return
			}
			if got == nil {
				t.Fatalf("Diff() = nil, want %+v", tc.want)
			}
			if got.Type != tc.want.Type || got.Path != tc.want.Path || got.Old != tc.want.Old || got.New != tc.want.New {
				t.Errorf("Diff() = %+v, want %+v", got, tc.want)
			}
		})
	}
}
