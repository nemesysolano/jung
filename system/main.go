package main

import (
	"context"
	"fmt"
	"jung/appcontext"
	"jung/cli"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/mux"
)

func StartHttp() {
	router := mux.NewRouter().StrictSlash(true)
	appContext := appcontext.ApplicationContext
	impl := appContext.Http
	httpPort := appContext.Environment.HttpPort
	// Create an HTTP server with Gorilla Mux router.
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", httpPort),
		Handler:      router,
		ReadTimeout:  15 * time.Minute,
		WriteTimeout: 15 * time.Minute,
	}

	// Bind handlers bind service methods to enpoints
	router.HandleFunc("/search", func(w http.ResponseWriter, r *http.Request) {
		impl.Search(w, r)
	}).Methods("POST")

	router.HandleFunc("/generate", func(w http.ResponseWriter, r *http.Request) {
		impl.GenerateText(w, r)
	}).Methods("POST")

	// Start the server in a separate Goroutine.
	go func() {
		log.Println(fmt.Sprintf("Starting the server on :%d", httpPort))
		if err := srv.ListenAndServe(); err != nil {
			log.Fatal(err)
		}
	}()

	// Implement graceful shutdown.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down the server...")

	// Set a timeout for shutdown (for example, 5 seconds).
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server shutdown error: %v", err)
	}
	log.Println("Server gracefully stopped")
}

func main() {
	fmt.Println("Jung Generative Trained Transformer")

	args := make([]string, len(os.Args)-1)

	if len(os.Args) < 2 {
		fmt.Println("No arguments provided; starting http server.")
		StartHttp()
	}

	copy(args, os.Args[1:])

	executorFunc, exists := cli.ExecutorsMap[args[0]]
	if exists {
		os.Exit(executorFunc(args))
	} else {
		fmt.Println("Usage:")
		fmt.Println("\tload <file|folder>: Load documents from a file or folder.")
		fmt.Println("\tsearch <query>: Search for documents.")
		fmt.Println("\tgenerate <user-id> <prompt>: Generate a response for a user prompt must be a quoted string.")
		os.Exit(-1)
	}

}
