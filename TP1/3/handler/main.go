package main

import (
	"fmt"
	"net/http"
	"time"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// On simule une latence d’E/S de 100ms (lecture fichier)
		time.Sleep(100 * time.Millisecond)
		fmt.Fprintln(w, "OK")
	})
	fmt.Println("Serveur de TP prêt sur http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}