package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"strings"
)

const htmlFile = "Polen soundboard V2.html"

func main() {
	// Allow overriding port via env or flag
	envPort := os.Getenv("PORT")
	if envPort == "" {
		envPort = "8080"
	}
	addr := flag.String("addr", ":"+envPort, "listen address (e.g., :8080)")
	flag.Parse()

	// Serve /sounds/* from the sounds directory (supports Range for mp3)
	http.Handle("/sounds/", http.StripPrefix("/sounds/", http.FileServer(http.Dir("sounds"))))

	// Root handler: serve your HTML for / and /index.html
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/", "/index.html":
			http.ServeFile(w, r, htmlFile)
			return
		}

		// Allow direct request to the file name with spaces
		if strings.TrimPrefix(r.URL.Path, "/") == htmlFile {
			http.ServeFile(w, r, htmlFile)
			return
		}

		// Fallback: try to serve any other file that exists (e.g., favicon)
		local := "." + r.URL.Path
		if st, err := os.Stat(local); err == nil && !st.IsDir() {
			http.ServeFile(w, r, local)
			return
		}
		http.NotFound(w, r)
	})

	log.Printf("Serving %q at http://localhost%s", htmlFile, *addr)
	log.Fatal(http.ListenAndServe(*addr, nil))
}
