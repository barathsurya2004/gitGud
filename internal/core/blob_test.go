package core

import (
	"compress/zlib"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestHashAndStoreIntegrationTest(t *testing.T) {
	tmpDir := t.TempDir()

	repoRoot := tmpDir

	objDir := filepath.Join(repoRoot, ".gg", "objects")

	os.MkdirAll(objDir, 0o777)

	testContent := "helloworld"
	sourcePath := filepath.Join(tmpDir, "hello.txt")
	os.WriteFile(sourcePath, []byte(testContent), 0o644)

	hash, err := HashAndStoreFile(repoRoot, sourcePath)
	if err != nil {
		t.Fatalf("HashAndStoreFile function failed : %v", err)
	}

	prefix := hash[:2]
	remainder := hash[2:]

	storedPath := filepath.Join(objDir, prefix, remainder)

	if _, err = os.Stat(storedPath); os.IsNotExist(err) {
		t.Fatalf("object was not stored at the expected path : %v", err)
	}

	f, err := os.Open(storedPath)
	if err != nil {
		t.Fatalf("could not open the file stored :%v", err)
	}

	defer f.Close()

	zr, err := zlib.NewReader(f)
	if err != nil {
		t.Fatalf("could not read1 the file stored :%v", err)
	}

	defer zr.Close()

	decompressed, err := io.ReadAll(zr)
	if err != nil {
		fmt.Println(string(decompressed))
		t.Fatalf("could not read the file stored :%v", err)
	}

	expectedHeader := fmt.Sprintf("blob %d\x00", len(testContent))
	expectedHeader = expectedHeader + testContent

	if string(decompressed) != expectedHeader {
		t.Errorf("Decompressed content does not match\n Got:%q\n Expected :%q", string(decompressed), expectedHeader)
	}
}
