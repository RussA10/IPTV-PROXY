package server

import (
	"compress/gzip"
	"io"
	"net/http"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
)

var gzipWriterPool = sync.Pool{
	New: func() interface{} {
		gz, _ := gzip.NewWriterLevel(io.Discard, gzip.BestSpeed)
		return gz
	},
}

type ginGzipWriter struct {
	gin.ResponseWriter
	gz          *gzip.Writer
	wroteHeader bool
	statusCode  int
	size        int
}

func (w *ginGzipWriter) WriteHeader(code int) {
	w.statusCode = code
	if code == http.StatusNoContent || code == http.StatusNotModified || code < 200 || (code >= 300 && code < 400) {
		w.wroteHeader = true
		w.ResponseWriter.WriteHeader(code)
	}
}

func (w *ginGzipWriter) WriteHeaderNow() {
	if !w.wroteHeader {
		w.wroteHeader = true
		if w.statusCode > 0 {
			w.ResponseWriter.WriteHeader(w.statusCode)
		}
		w.ResponseWriter.WriteHeaderNow()
	}
}

func (w *ginGzipWriter) startGzipIfNeeded() bool {
	if w.gz != nil {
		return true
	}
	code := w.statusCode
	if code == 0 {
		code = w.ResponseWriter.Status()
	}
	if code == http.StatusNoContent || code == http.StatusNotModified || (code > 0 && code < 200) || (code >= 300 && code < 400) {
		return false
	}
	if w.Header().Get("Content-Encoding") != "" {
		return false
	}
	w.Header().Del("Content-Length")
	w.Header().Set("Content-Encoding", "gzip")
	w.Header().Add("Vary", "Accept-Encoding")
	if code > 0 && !w.wroteHeader {
		w.ResponseWriter.WriteHeader(code)
	}
	w.wroteHeader = true
	gz := gzipWriterPool.Get().(*gzip.Writer)
	gz.Reset(w.ResponseWriter)
	w.gz = gz
	return true
}

func (w *ginGzipWriter) Write(data []byte) (int, error) {
	if len(data) == 0 {
		return 0, nil
	}
	if !w.startGzipIfNeeded() {
		if w.statusCode > 0 && !w.wroteHeader {
			w.wroteHeader = true
			w.ResponseWriter.WriteHeader(w.statusCode)
		}
		n, err := w.ResponseWriter.Write(data)
		w.size += n
		return n, err
	}
	n, err := w.gz.Write(data)
	w.size += n
	return n, err
}

func (w *ginGzipWriter) WriteString(s string) (int, error) {
	return w.Write([]byte(s))
}

func (w *ginGzipWriter) Size() int {
	return w.size
}

func (w *ginGzipWriter) Flush() {
	if w.gz != nil {
		_ = w.gz.Flush()
	}
	w.ResponseWriter.Flush()
}

func (w *ginGzipWriter) Close() {
	if w.gz != nil {
		_ = w.gz.Close()
		w.gz.Reset(io.Discard)
		gzipWriterPool.Put(w.gz)
		w.gz = nil
	} else if w.statusCode > 0 && !w.wroteHeader {
		w.wroteHeader = true
		w.ResponseWriter.WriteHeader(w.statusCode)
	}
}

// gzipMiddleware compresses JSON, XML, and HTML responses with gzip (BestSpeed)
// while skipping binary/media streaming and upgrade requests.
func gzipMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if ctx.Request.Method == http.MethodHead ||
			!strings.Contains(ctx.GetHeader("Accept-Encoding"), "gzip") ||
			ctx.GetHeader("Upgrade") != "" ||
			strings.Contains(ctx.GetHeader("Accept"), "text/event-stream") {
			ctx.Next()
			return
		}
		reqPath := ctx.Request.URL.Path
		if strings.HasSuffix(reqPath, "/api/media-proxy") || strings.Contains(reqPath, "/api/inspect") {
			ctx.Next()
			return
		}

		gw := &ginGzipWriter{ResponseWriter: ctx.Writer}
		ctx.Writer = gw
		defer gw.Close()

		ctx.Next()
	}
}
