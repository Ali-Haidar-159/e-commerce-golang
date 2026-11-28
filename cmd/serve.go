package cmd

import (
	"fmt"
	"net/http"

	"ali.com/market/middlewares"
	"ali.com/market/router"
)

func getPort() string {
	const PORT int = 3000

	return fmt.Sprintf(":%d", PORT)
}

func Serve() {

	// create the router
	productMux := http.NewServeMux()

	middlewareManager := middlewares.NewMiddleware()
	middlewareManager.Use(middlewares.Logger, middlewares.Test, middlewares.CORS_and_Preflight_Handler)

	// request-response cycle
	router.ProductRouter(productMux, middlewareManager)

	//CORS_and_Preflight_Handler(Test(Logger(productMux)))
	// req -> CORS_and_Preflight_Handler -> Test -> Logger -> productMux
	wrappedHandler := middlewareManager.WrapMux(productMux)

	// create the server obj
	server := &http.Server{
		Addr:    getPort(),
		Handler: wrappedHandler,
	}

	// run the server
	fmt.Println("Marketing Server Is Running At http://localhost:3000")
	err := server.ListenAndServe()

	if err != nil && err != http.ErrServerClosed {
		fmt.Println("Find An Error To Start A Server : ", err)
	}

}
