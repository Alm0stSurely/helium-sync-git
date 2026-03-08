package profile

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestScanProfileWithCache(t *testing.T) {
	// Create a temp directory structure
	tmpDir := t.TempDir()
	
	// Create Preferences directory with a file
	prefDir := filepath.Join(tmpDir, "Preferences")
	if err := os.MkdirAll(prefDir, 0755); err != nil {
		t.Fatal(err)
	}
	
	testFile := filepath.Join(prefDir, "test.txt")
	content := []byte("test content for checksum calculation")
	if err := os.WriteFile(testFile, content, 0644); err != nil {
		t.Fatal(err)
	}
	
	// First scan without cache
	entries, err := ScanProfile(tmpDir, nil)
	if err != nil {
		t.Fatalf("ScanProfile without cache failed: %v", err)
	}
	
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}
	
	if entries[0].FromCache {
		t.Error("first scan should not use cache")
	}
	
	if entries[0].Checksum == "" {
		t.Error("checksum should be computed")
	}
	
	// Build cache from first scan
	cache := make(map[string]CachedFileInfo)
	for _, e := range entries {
		cache[e.RelPath] = CachedFileInfo{
			Checksum: e.Checksum,
			Size:     e.Size,
			ModTime:  e.ModTime,
		}
	}
	
	// Second scan with cache - should use cached checksum
	entries2, err := ScanProfile(tmpDir, cache)
	if err != nil {
		t.Fatalf("ScanProfile with cache failed: %v", err)
	}
	
	if len(entries2) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries2))
	}
	
	if !entries2[0].FromCache {
		t.Error("second scan should use cache when metadata matches")
	}
	
	if entries2[0].Checksum != entries[0].Checksum {
		t.Error("cached checksum should match original")
	}
}

func TestScanProfileCacheInvalidation(t *testing.T) {
	// Create a temp directory structure
	tmpDir := t.TempDir()
	
	prefDir := filepath.Join(tmpDir, "Preferences")
	if err := os.MkdirAll(prefDir, 0755); err != nil {
		t.Fatal(err)
	}
	
	testFile := filepath.Join(prefDir, "test.txt")
	content := []byte("test content")
	if err := os.WriteFile(testFile, content, 0644); err != nil {
		t.Fatal(err)
	}
	
	// First scan
	entries, _ := ScanProfile(tmpDir, nil)
	
	cache := make(map[string]CachedFileInfo)
	for _, e := range entries {
		cache[e.RelPath] = CachedFileInfo{
			Checksum: e.Checksum,
			Size:     e.Size,
			ModTime:  e.ModTime,
		}
	}
	
	// Modify the file
	time.Sleep(10 * time.Millisecond) // Ensure different mod time
	newContent := []byte("modified content with different size")
	if err := os.WriteFile(testFile, newContent, 0644); err != nil {
		t.Fatal(err)
	}
	
	// Second scan - cache should be invalidated due to size change
	entries2, err := ScanProfile(tmpDir, cache)
	if err != nil {
		t.Fatalf("ScanProfile failed: %v", err)
	}
	
	if entries2[0].FromCache {
		t.Error("cache should be invalidated when file size changes")
	}
}

func BenchmarkScanProfileWithoutCache(b *testing.B) {
	tmpDir := b.TempDir()
	
	// Create multiple files
	prefDir := filepath.Join(tmpDir, "Preferences")
	os.MkdirAll(prefDir, 0755)
	
	for i := 0; i < 10; i++ {
		content := make([]byte, 10000)
		os.WriteFile(filepath.Join(prefDir, "file"+string(rune('0'+i))+".txt"), content, 0644)
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ScanProfile(tmpDir, nil)
	}
}

func BenchmarkScanProfileWithCache(b *testing.B) {
	tmpDir := b.TempDir()
	
	// Create multiple files
	prefDir := filepath.Join(tmpDir, "Preferences")
	os.MkdirAll(prefDir, 0755)
	
	for i := 0; i < 10; i++ {
		content := make([]byte, 10000)
		os.WriteFile(filepath.Join(prefDir, "file"+string(rune('0'+i))+".txt"), content, 0644)
	}
	
	// Pre-populate cache
	entries, _ := ScanProfile(tmpDir, nil)
	cache := make(map[string]CachedFileInfo)
	for _, e := range entries {
		cache[e.RelPath] = CachedFileInfo{
			Checksum: e.Checksum,
			Size:     e.Size,
			ModTime:  e.ModTime,
		}
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ScanProfile(tmpDir, cache)
	}
}
