package delivery

import (
	"net/http"

	"github.com/Juancesar123/testgolang/internal/delivery/http/handler"
	"github.com/gorilla/mux"
)

func NewRouter(customerH *handler.CustomerHandler, nationalityH *handler.NationalityHandler) *mux.Router {
	r := mux.NewRouter()

	r.Use(corsMiddleware)

	r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./web/index.html")
	}).Methods(http.MethodGet)

	api := r.PathPrefix("/api").Subrouter()
	api.HandleFunc("/customers", customerH.GetAll).Methods(http.MethodGet)
	api.HandleFunc("/customers/{id:[0-9]+}", customerH.GetByID).Methods(http.MethodGet)
	api.HandleFunc("/customers", customerH.Create).Methods(http.MethodPost)
	api.HandleFunc("/customers/{id:[0-9]+}", customerH.Update).Methods(http.MethodPut)
	api.HandleFunc("/customers/{id:[0-9]+}", customerH.Delete).Methods(http.MethodDelete)
	api.HandleFunc("/nationalities", nationalityH.GetAll).Methods(http.MethodGet)

	return r
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
