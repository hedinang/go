package router

import (
	"net/http"

	"x/controller"
)

func New(userController *controller.UserController) *http.ServeMux {
	mux := http.NewServeMux()
	userController.Register(mux)
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	return mux
}
