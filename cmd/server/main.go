package main

import (
	"context"
	"database/sql"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"project-test/config"
	productv1 "project-test/gen/go/api/proto/v1"
	productgrpc "project-test/internal/delivery/grpc"
	"project-test/internal/infrastructure/mqtt"
	"project-test/internal/repository"
	"project-test/internal/usecase"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	_ "github.com/lib/pq" // postgres driver
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	cfg := config.LoadConfig()

	// 1. Initialize DB
	db, err := sql.Open("postgres", cfg.DSN())
	if err != nil {
		log.Fatalf("Failed to open DB connection: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Printf("Failed to ping DB, it might not be ready yet: %v", err)
		// We could implement retry mechanism here
	}

	// 2. Setting up Dependency Injection
	repo := repository.NewProductRepository(db)

	publisher, err := mqtt.NewMQTTPublisher(cfg.MQTTBroker, cfg.MQTTClient)
	if err != nil {
		log.Printf("Failed to initialize MQTT publisher (events will not be emitted): %v", err)
	}

	uc := usecase.NewProductUseCase(repo, publisher)
	handler := productgrpc.NewProductHandler(uc)

	// 3. Setup gRPC Server
	grpcServer := grpc.NewServer()
	productv1.RegisterProductServiceServer(grpcServer, handler)

	// Start gRPC server in background
	grpcListener, err := net.Listen("tcp", ":"+cfg.GRPCPort)
	if err != nil {
		log.Fatalf("Failed to listen on gRPC port: %v", err)
	}

	go func() {
		log.Printf("Starting gRPC Server on port %s", cfg.GRPCPort)
		if err := grpcServer.Serve(grpcListener); err != nil {
			log.Fatalf("Failed to serve gRPC: %v", err)
		}
	}()

	// 4. Setup gRPC-Gateway (HTTP Server)
	ctx := context.Background()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	mux := runtime.NewServeMux()
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}

	// Proxy to local gRPC port
	grpcEndpoint := "localhost:" + cfg.GRPCPort
	err = productv1.RegisterProductServiceHandlerFromEndpoint(ctx, mux, grpcEndpoint, opts)
	if err != nil {
		log.Fatalf("Failed to register gateway: %v", err)
	}

	// Setup custom router to handle Swagger UI /api-docs together with Gateway
	router := http.NewServeMux()

	// Serve OpenAPI JSON definition
	router.HandleFunc("/api-docs/swagger.json", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "gen/openapiv2/product/v1/product.swagger.json")
	})

	// Serve simple swagger UI
	router.HandleFunc("/api-docs/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(`<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <title>Swagger UI</title>
  <link rel="stylesheet" href="https://cdnjs.cloudflare.com/ajax/libs/swagger-ui/4.15.5/swagger-ui.css" />
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://cdnjs.cloudflare.com/ajax/libs/swagger-ui/4.15.5/swagger-ui-bundle.js"></script>
  <script src="https://cdnjs.cloudflare.com/ajax/libs/swagger-ui/4.15.5/swagger-ui-standalone-preset.js"></script>
  <script>
    window.onload = () => {
      window.ui = SwaggerUIBundle({
        url: '/api-docs/swagger.json',
        dom_id: '#swagger-ui',
        presets: [
          SwaggerUIBundle.presets.apis,
          SwaggerUIStandalonePreset
        ],
        layout: "StandaloneLayout",
      });
    };
  </script>
</body>
</html>`))
	})

	// Mount grpc-gateway to root
	router.Handle("/", mux)

	httpServer := &http.Server{
		Addr:    ":" + cfg.HTTPPort,
		Handler: router,
	}

	go func() {
		log.Printf("Starting HTTP Gateway on port %s", cfg.HTTPPort)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to serve HTTP: %v", err)
		}
	}()

	// 5. Graceful Shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	grpcServer.GracefulStop()

	ctxShutdown, cancelShutdown := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelShutdown()
	if err := httpServer.Shutdown(ctxShutdown); err != nil {
		log.Fatalf("Gateway Shutdown Failed: %v", err)
	}

	log.Println("Server exiting")
}
