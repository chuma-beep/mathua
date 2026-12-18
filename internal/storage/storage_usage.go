package storage

import (
	"context"
	"fmt"
)

// StorageUsageStore reports the current stored bytes so the metering worker can
// publish a storage gauge without walking the object store on every request.
type StorageUsageStore interface {
	StorageUsageBytes(ctx context.Context) (int64, error)
}

var _ StorageUsageStore = (*SQLiteStore)(nil)
var _ StorageUsageStore = (*PostgresStore)(nil)

func (s *SQLiteStore) StorageUsageBytes(ctx context.Context) (int64, error) {
	var docs, integrations, avatars, reports, pageCount, pageSize int64
	queries := []struct {
		q    string
		dest *int64
	}{
		{`SELECT COALESCE(SUM(size_bytes), 0) FROM course_documents`, &docs},
		{`SELECT COALESCE(SUM(size_bytes), 0) FROM integration_documents`, &integrations},
		{`SELECT COALESCE(SUM(length(bytes)), 0) FROM avatar_images`, &avatars},
		{`SELECT COALESCE(SUM(length(bytes)), 0) FROM report_images`, &reports},
		{`PRAGMA page_count`, &pageCount},
		{`PRAGMA page_size`, &pageSize},
	}
	for _, q := range queries {
		if err := s.db.QueryRowContext(ctx, q.q).Scan(q.dest); err != nil {
			return 0, fmt.Errorf("storage usage: %w", err)
		}
	}
	return docs + integrations + avatars + reports + pageCount*pageSize, nil
}

func (s *PostgresStore) StorageUsageBytes(ctx context.Context) (int64, error) {
	var total int64
	err := s.db.QueryRowContext(ctx, `
		SELECT pg_database_size(current_database())
		     + COALESCE((SELECT SUM(size_bytes) FROM course_documents), 0)
		     + COALESCE((SELECT SUM(size_bytes) FROM integration_documents), 0)
		     + COALESCE((SELECT SUM(octet_length(bytes)) FROM avatar_images), 0)
		     + COALESCE((SELECT SUM(octet_length(bytes)) FROM report_images), 0)
	`).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("storage usage: %w", err)
	}
	return total, nil
}
