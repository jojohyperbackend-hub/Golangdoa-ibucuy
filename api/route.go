package api

import (
	"net/http"

	"doa-ibucuy/presenter"
)

// RegisterRoutes mendaftarkan semua endpoint API
func RegisterRoutes(userPresenter *presenter.UserPresenter) {
	http.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		userPresenter.Ping(w)
	})

	http.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			userPresenter.GetUsers(w)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})
}
