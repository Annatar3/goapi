package main

import (
	"fmt"
	"net/http"

	"github.com/Annatar3/goapi/internal/handlers"
	"github.com/go-chi/chi"
	log "github.com/sirupsen/logrus"
)

func main(){

	log.SetReportCaller(true)
	var r *chi.Mux = chi.NewRouter()
	handlers.Handler(r)

	fmt.Println("Starting GO API server ....")
	fmt.Println(` 
_______________
< GO API SERVER >
 ---------------
        \   ^__^
         \  (oo)\_______
            (__)\       )\/\
                ||----w |
                ||     ||
	`)

	err := http.ListenAndServe("localhost:8008", r)
	if err != nil{
		log.Error(err)
	}
}