package main

import (
	"fmt"
	"net/http"
)

type hotdog int

func (m hotdog) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Mcleod-Key", "this is from mcleod")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintln(w, "<h1>Any code you want in this func</h1>")
	w.Write([]byte("yes"))
	x := []byte{}
	x = append(x, 1)
	x = append(x, 33)
	w.Write(x)

	w.Write([]byte("yes"))
	fmt.Println([]byte("yes"))

	w.Write([]byte("yes"))

}

func main() {
	var d hotdog
	http.ListenAndServe(":8080", d)
}
