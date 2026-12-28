package main

import (
	"net/http"
)

type api struct {
        addr string
}

func (s *api) indexHandler(w http.ResponseWriter, r *http.Request) {
        w.Write([]byte("Index page"))
}

func (s *api) usersHandler(w http.ResponseWriter, r *http.Request) {
        w.Write([]byte("Users page"))
}

func main() {
        a := &api{addr: ":8888"}

        mux := http.NewServeMux()

        srv := &http.Server{
                Addr:    a.addr,
                Handler: mux,
        }

        mux.HandleFunc("GET /{$}", a.indexHandler)
        mux.HandleFunc("GET /users", a.usersHandler)

        srv.ListenAndServe()
}