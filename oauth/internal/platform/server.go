package platform

import (
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

var page = template.Must(template.New("page").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><title>{{.}}</title><style>body{font:18px system-ui;color:#183445;background:#eff6f4;margin:10% auto;max-width:40rem;padding:2rem}small{color:#007264}</style><small>OAUTH / LOCAL LAB</small><h1>{{.}}</h1><p>Baseline running. Protocol routes are disabled.</p><a href="/healthz">Check liveness</a></html>`))

func Router(name string) *http.ServeMux {
	m := http.NewServeMux()
	m.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "ok\n") })
	m.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) { page.Execute(w, name) })
	return m
}
func Run(name, port string) {
	host := "127.0.0.1"
	if os.Getenv("LAB_CONTAINER") == "1" {
		host = "0.0.0.0"
	}
	server := http.Server{Addr: host + ":" + port, Handler: Router(name), ReadHeaderTimeout: 5 * time.Second}
	log.Println(name, server.Addr)
	log.Fatal(server.ListenAndServe())
}
