package storage

import (
	"fmt"
	"testing"
)

// These vectors are also asserted by scripts/test_import_neon_usage.py.
// Keep both in sync so the operator importer and storage.hashInfraRecord
// compute the same record hash.
func TestHashInfraRecordImporterVectors(t *testing.T) {
	cases := []struct {
		name string
		part []string
		want string
	}{
		{
			name: "compute cu seconds",
			part: []string{
				"neon", "postgres", "compute_cu_seconds",
				"2026-12-14", "2026-12-15", "cu_seconds",
				"neon_consumption_history_v2", fmt.Sprintf("%.6f", 84.0),
			},
			want: "c29f3478126e9b07b89a5bdb0eac6f85",
		},
		{
			name: "public transfer bytes",
			part: []string{
				"neon", "postgres", "public_network_transfer_bytes",
				"2026-12-14", "2026-12-15", "bytes",
				"neon_consumption_history_v2", fmt.Sprintf("%.6f", 1414.0),
			},
			want: "1778a85861ad1bfcd8b241f9895dbcdc",
		},
		{
			name: "fractional compute value",
			part: []string{
				"neon", "postgres", "compute_cu_seconds",
				"2026-12-15", "2026-12-16", "cu_seconds",
				"neon_consumption_history_v2", fmt.Sprintf("%.6f", 123.5),
			},
			want: "3a1e1a8acc45ed026631ce4aca96db23",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := hashInfraRecord(tc.part...); got != tc.want {
				t.Fatalf("hashInfraRecord = %q, want %q", got, tc.want)
			}
		})
	}
}
