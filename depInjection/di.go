package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
)

// 'writer' is any interface that implements the 'Writer' interface; easier to inject than a concrete type
func Greet(writer io.Writer, name string) {
	fmt.Fprintf(writer, "Hello, %s", name)
}

func MyGreeterHandler(w http.ResponseWriter, r *http.Request) {
	Greet(w, "world")
}

func main() {
	// Greet(os.Stdout, "world")
	log.Fatal(http.ListenAndServe(":5001", http.HandlerFunc(MyGreeterHandler)))
}
