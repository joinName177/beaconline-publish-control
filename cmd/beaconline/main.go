package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/joinName177/beaconline-publish-control/internal/httpapi"
	"github.com/joinName177/beaconline-publish-control/internal/service"
	"github.com/joinName177/beaconline-publish-control/internal/store"
)

func main() {
	var address string
	var dataDir string
	flag.StringVar(&address, "listen", ":8080", "HTTP listen address")
	flag.StringVar(&dataDir, "data-dir", "./data", "persistent data directory")
	flag.Parse()

	repository, err := store.Open(filepath.Join(dataDir, "beaconline.json"))
	if err != nil {
		log.Fatal(err)
	}
	app := service.New(repository, time.Now)
	server := &http.Server{Addr: address, Handler: httpapi.New(app)}
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		log.Printf("beaconline listening on %s", address)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()
	<-stop
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Printf("shutdown: %v", err)
	}
}
