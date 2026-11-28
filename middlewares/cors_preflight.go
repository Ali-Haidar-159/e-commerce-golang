package middlewares

import (
	"fmt"
	"net/http"
)

func CORS_and_Preflight_Handler(next http.Handler) http.Handler {

	handleAllReq := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,PATCH,DELETE,OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Content-Type", "application/json")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		fmt.Println("I am from cors handler - start")

		next.ServeHTTP(w, r)

		fmt.Println("I am from cors handler - end")

	}

	handler := http.HandlerFunc(handleAllReq)
	return handler

}
