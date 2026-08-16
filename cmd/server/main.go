package main

import (
	"log"
	"net/http"

	"opera-prop-repair/internal/handler"
	"opera-prop-repair/internal/service"
	"opera-prop-repair/internal/store"
)

func main() {
	memStore := store.NewMemoryStore()
	svc := service.NewService(memStore)
	h := handler.NewHandler(svc)

	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	log.Println("服务器启动，监听 :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
