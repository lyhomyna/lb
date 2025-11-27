package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
)

func main() {
	port := flag.String("p", "", "port") 
	flag.Parse()

	http.HandleFunc("/", func(w http.ResponseWriter, req *http.Request) {
		log.Printf("GOT REQ FROM: %s", req.RemoteAddr)
		fmt.Fprintf(w, "Done on port %s\n", *port)
	})

	log.Printf("Mock server running on :%s (latency 200ms)", *port)
	log.Fatal(http.ListenAndServe(":"+*port, nil))
}
