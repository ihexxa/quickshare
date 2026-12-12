package static

import (
	"compress/gzip"
	"embed"
	"io/fs"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
)

//go:embed public/*
var embedFS embed.FS

type EmbedStaticFS struct {
	http.FileSystem
}

func NewEmbedStaticFS() (*EmbedStaticFS, error) {
	// the public folder will temporarily be copied to here in building
	publicFS, err := fs.Sub(embedFS, "public")
	if err != nil {
		return nil, err
	}
	httpFS := http.FS(publicFS)

	return &EmbedStaticFS{
		FileSystem: httpFS,
	}, nil
}

func (efs *EmbedStaticFS) Exists(prefix string, path string) bool {
	// prefix should already be considered by http.FileSystem
	_, err := efs.Open(path)
	if err != nil {
		// TODO: need more checking
		// if errors.Is(err, fs.ErrNotExist) {
		return false
	}
	return true
}

type gzipResponseWriter struct {
	gin.ResponseWriter
	writer *gzip.Writer
}

func (w *gzipResponseWriter) Write(data []byte) (int, error) {
	w.prepareHeaders()
	return w.writer.Write(data)
}

func (w *gzipResponseWriter) WriteString(data string) (int, error) {
	w.prepareHeaders()
	return w.writer.Write([]byte(data))
}

func (w *gzipResponseWriter) WriteHeader(code int) {
	w.prepareHeaders()
	w.ResponseWriter.WriteHeader(code)
}

func (w *gzipResponseWriter) prepareHeaders() {
	w.Header().Del("Content-Length")
	w.Header().Set("Content-Encoding", "gzip")
	w.Header().Add("Vary", "Accept-Encoding")
}

// Middleware adds cache headers and gzip content encoding to static assets.
func Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead {
			c.Next()
			return
		}

		if !isStaticPath(path) {
			c.Next()
			return
		}

		setCacheHeaders(c, path)

		if !isCompressiblePath(path) || !acceptsGzip(c.Request.Header.Get("Accept-Encoding")) {
			c.Next()
			return
		}

		gzipWriter := gzip.NewWriter(c.Writer)
		writer := &gzipResponseWriter{
			ResponseWriter: c.Writer,
			writer:         gzipWriter,
		}
		c.Writer = writer
		defer func() {
			_ = gzipWriter.Close()
			c.Writer = writer.ResponseWriter
		}()

		c.Next()
	}
}

func isStaticPath(path string) bool {
	path = strings.TrimSuffix(path, "/")
	return path == "" ||
		path == "/index.html" ||
		strings.Contains(path, "/assets/") ||
		strings.Contains(path, "/js/") ||
		strings.Contains(path, "/css/") ||
		strings.Contains(path, "/font/") ||
		strings.Contains(path, "/img/") ||
		path == "/manifest.json" ||
		strings.HasSuffix(path, ".html")
}

func setCacheHeaders(c *gin.Context, path string) {
	name := filepath.Base(path)
	if path == "" || path == "/" || strings.HasSuffix(name, ".html") {
		c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
		return
	}

	if strings.HasSuffix(name, ".bundle.js") || strings.HasSuffix(name, ".js") {
		c.Header("Cache-Control", "public, max-age=31536000")
		return
	}

	if strings.HasSuffix(name, ".css") {
		c.Header("Cache-Control", "public, max-age=86400")
		return
	}

	c.Header("Cache-Control", "public, max-age=604800")
}

func isCompressiblePath(path string) bool {
	name := strings.ToLower(filepath.Base(path))
	return strings.HasSuffix(name, ".js") ||
		strings.HasSuffix(name, ".css") ||
		strings.HasSuffix(name, ".html") ||
		strings.HasSuffix(name, ".json") ||
		strings.HasSuffix(name, ".svg")
}

func acceptsGzip(value string) bool {
	for _, encoding := range strings.Split(value, ",") {
		if strings.EqualFold(strings.TrimSpace(strings.SplitN(encoding, ";", 2)[0]), "gzip") {
			return true
		}
	}
	return false
}
