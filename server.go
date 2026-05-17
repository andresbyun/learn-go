package main

import (
	"fmt"
	"net/http"
)

func main() {
	const port uint16 = 8000

	fmt.Println("Starting server...")

	http.HandleFunc("/", func(w http.ResponseWriter, r  *http.Request) {
		fmt.Fprintf(w, "Hello, requested: %s\n", r.URL.Path)
	})

	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	x := fmt.Sprintf(":%d", port)
	fmt.Printf("Serving to http://localhost%s!\n", x)
	http.ListenAndServe(x, nil)
}

