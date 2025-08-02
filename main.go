package main

import (
	"fmt"
	"math/rand"
	"net/http"
	"os"

	log "github.com/sirupsen/logrus"
)

const SERVICE_NAME = "echo"
const APP_PORT = "APP_PORT"
const DEFAULT_PORT = ":3030"

func handleEcho(w http.ResponseWriter, r *http.Request) {
	message := r.URL.Query().Get("message")

	if len(message) <= 0 {
		log.WithFields(log.Fields{"service": SERVICE_NAME}).Error("Missing 'message' query param")
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, "missing 'message' query param")
		return
	}

	if rand.Intn(100) > 90 {
		log.WithFields(log.Fields{"service": SERVICE_NAME}).Error("Simulated 10% error")
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprint(w, "Simulated 10% error")
		return
	}

	log.WithFields(log.Fields{"service": SERVICE_NAME}).Infof("Got message: %s", message)
	fmt.Fprintf(w, message)
}

func main() {
	port := os.Getenv(APP_PORT)
	if len(port) <= 0 {
		port = DEFAULT_PORT
	}
	http.HandleFunc("/echo", handleEcho)
	log.WithFields(log.Fields{"service": SERVICE_NAME}).Infof("echosvc started on port %s", port)
	log.WithFields(log.Fields{"service": SERVICE_NAME}).Fatal(http.ListenAndServe(port, nil))
}
