package main

import (
	"embed"
	"encoding/json"
	"io/fs"
	"log"
	"net/http"
	"os"
)

//go:embed static
var staticFS embed.FS

func main() {
	web, err := fs.Sub(staticFS, "static")
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()

	// Todo el contenido del sitio sale de aquí (ver contenido.go).
	mux.HandleFunc("/api/sitio", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		if err := json.NewEncoder(w).Encode(sitio()); err != nil {
			http.Error(w, "no se pudo generar el contenido", http.StatusInternalServerError)
		}
	})

	// Archivos estáticos: index.html, estilos, script e imágenes.
	mux.Handle("/", http.FileServer(http.FS(web)))

	puerto := os.Getenv("PORT")
	if puerto == "" {
		puerto = "8080"
	}
	log.Printf("Valle del Potrero en http://localhost:%s", puerto)
	log.Fatal(http.ListenAndServe(":"+puerto, mux))
}
