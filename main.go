package main

import (
	"fmt"
	"math/rand"
	"net/http"
	"os"
	"strconv"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	log "github.com/sirupsen/logrus"
)

const SERVICE_NAME = "echo"
const APP_PORT = "APP_PORT"
const DEFAULT_PORT = ":3030"

var (
	registry     = prometheus.NewRegistry()
	echo_invokes = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "echo_total",
			Help: "Total number of /echo invocations",
		},
		[]string{"http_status_code", "service"},
	)
)

func handleEcho(w http.ResponseWriter, r *http.Request) {
	message := r.URL.Query().Get("message")

	if len(message) <= 0 {
		log.WithFields(log.Fields{"service": SERVICE_NAME, "errorcode": http.StatusBadRequest}).Error("Missing 'message' query param")
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, "missing 'message' query param")
		echo_invokes.WithLabelValues(strconv.Itoa(http.StatusBadRequest), SERVICE_NAME).Inc()
		return
	}

	if rand.Intn(100) > 90 {
		log.WithFields(log.Fields{"service": SERVICE_NAME, "errorcode": http.StatusInternalServerError}).Error("Simulated 10% error")
		w.WriteHeader(http.StatusInternalServerError)
		echo_invokes.WithLabelValues(strconv.Itoa(http.StatusInternalServerError), SERVICE_NAME).Inc()
		fmt.Fprint(w, "Simulated 10% error")
		return
	}

	log.WithFields(log.Fields{"service": SERVICE_NAME, "errorcode": http.StatusOK}).Infof("Got message: %s", message)
	w.WriteHeader(http.StatusOK)
	echo_invokes.WithLabelValues(strconv.Itoa(http.StatusOK), SERVICE_NAME).Inc()
	fmt.Fprintf(w, message)
}

func defaultHandler(w http.ResponseWriter, r *http.Request) {
	echo_invokes.WithLabelValues(strconv.Itoa(http.StatusNotFound), SERVICE_NAME).Inc()
	log.WithFields(log.Fields{"service": SERVICE_NAME, "errorcode": http.StatusNotFound}).Warnf("Not found: %s", r.URL.Path)
	http.NotFound(w, r)
}

func main() {
	port := os.Getenv(APP_PORT)
	if len(port) <= 0 {
		port = DEFAULT_PORT
	}
	log.SetFormatter(&log.JSONFormatter{})
	registry.MustRegister(echo_invokes)

	mux := http.NewServeMux()

	mux.HandleFunc("/echo", handleEcho)
	mux.Handle("/metrics", promhttp.HandlerFor(
		registry, promhttp.HandlerOpts{EnableOpenMetrics: true},
	))
	mux.HandleFunc("/", defaultHandler)

	log.WithFields(log.Fields{"service": SERVICE_NAME}).Infof("echosvc started on port %s", port)
	log.WithFields(log.Fields{"service": SERVICE_NAME}).Fatal(http.ListenAndServe(port, mux))
}
