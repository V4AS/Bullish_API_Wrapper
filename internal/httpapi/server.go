package httpapi

import (
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"bullish-api/internal/bullish"
	"bullish-api/internal/config"
)

type Server struct {
	cfg              config.Config
	client           *bullish.Client
	logger           *log.Logger
	orderByIDPrefix  string
	stateMu          sync.RWMutex
	leverageBySymbol map[string]string
	marginModeBySymbol map[string]string
	positionModeBySymbol map[string]string
	defaultMarginMode string
	defaultPositionMode string
}

func NewServer(cfg config.Config, client *bullish.Client, logger *log.Logger) *Server {
	base := strings.TrimRight(cfg.ServerBase, "/")
	return &Server{
		cfg:             cfg,
		client:          client,
		logger:          logger,
		orderByIDPrefix: base + "/orders/",
		leverageBySymbol: map[string]string{},
		marginModeBySymbol: map[string]string{},
		positionModeBySymbol: map[string]string{},
		defaultMarginMode: "CROSS",
		defaultPositionMode: "ONEWAY",
	}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	base := strings.TrimRight(s.cfg.ServerBase, "/")

	mux.Handle("/health", http.HandlerFunc(s.handleHealth))
	mux.Handle(base+"/orders", s.withLogging(http.HandlerFunc(s.handleOrders)))
	mux.Handle(base+"/orders/all", s.withLogging(http.HandlerFunc(s.handleOrdersAll)))
	mux.Handle(base+"/orders/", s.withLogging(http.HandlerFunc(s.handleOrderByIDRoute)))
	mux.Handle(base+"/positions", s.withLogging(http.HandlerFunc(s.handlePositions)))
	mux.Handle(base+"/instruments", s.withLogging(http.HandlerFunc(s.handleInstruments)))
	mux.Handle(base+"/balance", s.withLogging(http.HandlerFunc(s.handleBalance)))
	mux.Handle(base+"/trades", s.withLogging(http.HandlerFunc(s.handleTrades)))
	mux.Handle(base+"/leverage", s.withLogging(http.HandlerFunc(s.handleLeverage)))
	mux.Handle(base+"/margin-mode", s.withLogging(http.HandlerFunc(s.handleMarginMode)))
	mux.Handle(base+"/position-mode", s.withLogging(http.HandlerFunc(s.handlePositionMode)))

	return mux
}

func (s *Server) handleOrderByIDRoute(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	if strings.HasSuffix(path, "/all") {
		s.handleOrdersAll(w, r)
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "only GET is supported for order by ID", "wrapper", nil)
		return
	}
	s.handleGetOrderByID(w, r)
}

func (s *Server) withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := &responseWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rw, r)
		s.logger.Printf("%s %s %d %s", r.Method, r.URL.Path, rw.status, time.Since(start))
	})
}

type responseWriter struct {
	http.ResponseWriter
	status int
}

func (w *responseWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}
