// package main

// import (
// 	"fmt"
// 	"log"
// 	"net/http"
// )

// func healthz(w http.ResponseWriter, r *http.Request) {
// 	fmt.Fprintln(w, "OK")
// }

// func main() {
// 	http.HandleFunc("/healthz", healthz)
// 	log.Println("Starting server on :8000")
// 	log.Fatal(http.ListenAndServe(":8000", nil))
// }


package main

import (
	"fmt"
	"log"

	"docpilot/internal/client"
)

func main() {
	rag := client.New("http://localhost:8000")

	body, err := rag.Health()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(string(body))
}