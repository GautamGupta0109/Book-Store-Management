package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gautamgupta0109/go-bookstore/pkg/routes"
	"github.com/gorilla/mux"
	_ "github.com/jinzhu/gorm/dialects/mysql"
)

func main() {
	r := mux.NewRouter()
	routes.RegisterBookStoreRoutes(r)
	http.Handle("/", r)
	fmt.Println("Server starting at port 8080")
	log.Fatal(http.ListenAndServe("localhost:8080", r))
}
