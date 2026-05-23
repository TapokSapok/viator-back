package httpapi

import "net/http"

type RouterDeps struct {
}

func NewRouter(deps RouterDeps) http.Handler {
	mux := http.NewServeMux()

	return mux
}
