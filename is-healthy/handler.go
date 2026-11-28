package is_healthy

import "net/http"

type handler struct {
	Prefix string
}

func NewHandler() *handler {
	return &handler{
		Prefix: "is-healthy",
	}
}

func (h *handler) Health(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("OK"))
}
