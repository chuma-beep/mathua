package integrations

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// BenchmarkDriveList measures one page of Drive metadata through the adapter,
// including the HTTP round trip and the JSON decode. It is a sizing number, not
// a load test.
func BenchmarkDriveList(b *testing.B) {
	var page strings.Builder
	page.WriteString(`{"files":[`)
	for i := 0; i < 100; i++ {
		if i > 0 {
			page.WriteString(",")
		}
		fmt.Fprintf(&page, `{"id":"file-%d","name":"Week %d notes.pdf","mimeType":"application/pdf","size":"10240","modifiedTime":"2026-11-30T12:00:00Z"}`, i, i)
	}
	page.WriteString(`]}`)
	body := page.String()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
	defer server.Close()
	drive := NewGoogleDriveWithBase(server.URL, &http.Client{})
	b.SetBytes(int64(len(body)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		list, err := drive.List(context.Background(), "token", DriveQuery{})
		if err != nil {
			b.Fatal(err)
		}
		if len(list.Files) != 100 {
			b.Fatalf("files = %d", len(list.Files))
		}
	}
}
