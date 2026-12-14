package core_cookie

import (
	"context"
	"net"
	"net/http"
	"strings"

	"google.golang.org/grpc/metadata"
)

// WithForwardedMetadata функция — ключ к передаче контекста от браузера к внутренним сервисам.
// она создает массив, в которую копирует значения с хедеров, например "Authorization" если он есть в хедере, то данные превращаются в
// "authorization", "токен" и пишет их в конце в метадату(аналог хедеров но для grpc). и создает новый контекст, в который «заворачивается» metadata.MD для исходящего запроса.
func WithForwardedMetadata(r *http.Request) context.Context {

	pairs := []string{}
	if v := r.Header.Get("Cookie"); v != "" {
		pairs = append(pairs, "cookie", v)
	}
	if v := r.Header.Get("Authorization"); v != "" {
		pairs = append(pairs, "authorization", v)
	}
	if v := r.Header.Get("User-Agent"); v != "" {
		pairs = append(pairs, "user-agent", v)
	}

	clientIP := r.RemoteAddr
	if host, _, err := net.SplitHostPort(clientIP); err == nil {
		clientIP = host
	}
	if v := r.Header.Get("X-Forwarded-For"); v != "" {
		clientIP = strings.TrimSpace(strings.Split(v, ",")[0])
	}
	if clientIP != "" {
		pairs = append(pairs, "x-client-ip", clientIP)
	}

	if len(pairs) == 0 {
		return r.Context()
	}
	md := metadata.Pairs(pairs...)
	return metadata.NewOutgoingContext(r.Context(), md)
}

// WriteSetCookiesFromMetadata достает значение по ключу "set-cookie" из метадаты и пишет его в хедер
func WriteSetCookiesFromMetadata(w http.ResponseWriter, md metadata.MD) {
	for _, sc := range md.Get("set-cookie") {
		w.Header().Add("Set-Cookie", sc)
	}
}
