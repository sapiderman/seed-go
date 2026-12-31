package static

import (
	"embed"
	"io/fs"
	"log/slog"
	"os"
	"strings"

	"net/http"
)

var (
	//go:embed swagger
	EmbedFs embed.FS
)

// FileData is the file type
type FileData struct {
	ContentType string
	Content     []byte
}

// GetFileSystem returns the embedded filesystem
func GetFileSystem() http.FileSystem {
	logf := slog.With("module", "swagger", "fn", "GetFileSystem")

	logf.Info("using embed mode")
	fsys, err := fs.Sub(EmbedFs, "swagger")
	if err != nil {
		logf.Error("sub filesystem failed", "err", err)
		panic(err)
	}

	return http.FS(fsys)
}

func IsDir(path string) bool {
	for _, s := range GetPathTree("swagger") {
		if s == "[DIR]"+path {
			return true
		}
	}
	return false
}

// GetPathTree reads the directory tree
func GetPathTree(path string) []string {
	logf := slog.With("module", "swagger", "fn", "GetPathTree")
	logf.Info("reading path", "path", path)

	var entries []os.DirEntry
	var err error
	if strings.HasPrefix(path, "./") {
		entries, err = EmbedFs.ReadDir(path[2:])
	} else {
		entries, err = EmbedFs.ReadDir(path)
	}
	ret := make([]string, 0)
	if err != nil {
		logf.Error("read dir failed", "err", err)
		return ret
	}
	logf.Info("path entries", "path", path, "entries", len(entries))
	for _, e := range entries {
		if e.IsDir() {
			ret = append(ret, "[DIR]"+path+"/"+e.Name())
			ret = append(ret, GetPathTree(path+"/"+e.Name())...)
		} else {
			ret = append(ret, path+"/"+e.Name())
		}
	}
	return ret
}

// GetFile
func GetFile(path string) (*FileData, error) {
	bytes, err := EmbedFs.ReadFile(path)
	if err != nil {
		return nil, err
	}
	mimeType, err := MimeForFileName(path)
	if err != nil {
		return &FileData{
			ContentType: http.DetectContentType(bytes),
			Content:     bytes,
		}, nil
	}
	return &FileData{
		ContentType: mimeType,
		Content:     bytes,
	}, nil
}
