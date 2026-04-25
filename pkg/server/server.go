package server

import (
	"fmt"
	"net/http"

	"Go_final_project/pkg/api"
)

func Run() error {
	api.Init()

	port := 7540
	webDir := "web"

	http.Handle("/", http.FileServer(http.Dir(webDir)))
	fmt.Printf("Server started: http://localhost:%d", port)
	return http.ListenAndServe(fmt.Sprintf(":%d", port), nil)

}
