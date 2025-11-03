package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gorilla/mux"
	"github.com/jmoiron/sqlx"
	"github.com/rakuten-mobile-bss/cpms/internal/api"
	"github.com/rakuten-mobile-bss/cpms/internal/messaging"
	"github.com/rakuten-mobile-bss/cpms/internal/repository"
	"github.com/rakuten-mobile-bss/cpms/internal/service"
)

const port = ":8080"

// Retry constants
const maxRetries = 15
const retryDelay = 5 * time.Second

func main() {
	ctx := context.Background()

	// --- 1. Load Configuration ---
	dbURL := os.Getenv("DATABASE_URL")
	kafkaBrokers := []string{os.Getenv("KAFKA_BROKERS")}

	if dbURL == "" || kafkaBrokers[0] == "" {
		log.Fatal("FATAL: DATABASE_URL and KAFKA_BROKERS must be set.")
	}

	// --- 2. Initialize Infrastructure with Robust Retry Logic ---

	// Variables for successful connections (renamed to avoid shadowing issues)
	var dbConn *sqlx.DB
	var producerConn messaging.PlanEventProducer

	// 2a. Database Initialization
	for i := 0; i < maxRetries; i++ {
		log.Printf("Attempting to connect to PostgreSQL (Attempt %d/%d)...", i+1, maxRetries)

		// Use a temporary variable to capture the result of the function
		tempDB, err := repository.NewPostgresDB(ctx, dbURL)

		if err == nil {
			dbConn = tempDB // Assign successful connection to the outer variable
			log.Println("✅ Successfully connected to PostgreSQL.")
			defer dbConn.Close() // Defer the close on the successful connection
			break                // Success!
		}

		if i == maxRetries-1 {
			log.Fatalf("FATAL: Could not connect to DB after %d attempts: %v", maxRetries, err)
		}
		log.Printf("DB connection failed: %v. Retrying in %v...", err, retryDelay)
		time.Sleep(retryDelay)
	}

	// 2b. Kafka Producer Initialization
	for i := 0; i < maxRetries; i++ {
		log.Printf("Attempting to initialize Kafka Producer (Attempt %d/%d)...", i+1, maxRetries)

		tempProducer, kafkaErr := messaging.NewKafkaProducer(kafkaBrokers)

		if kafkaErr == nil {
			producerConn = tempProducer // Assign successful producer to the outer variable
			log.Println("✅ Initialized Kafka Producer.")
			defer producerConn.Close()
			break // Success!
		}

		if i == maxRetries-1 {
			log.Fatalf("FATAL: Could not initialize Kafka Producer after %d attempts: %v", maxRetries, kafkaErr)
		}

		log.Printf("Kafka initialization failed: %v. Retrying in %v...", kafkaErr, retryDelay)
		time.Sleep(retryDelay)
	}

	// Check if DB or Producer were initialized successfully before continuing
	// This check is now effective because dbConn and producerConn will be non-nil on success.
	if dbConn == nil || producerConn == nil {
		log.Fatal("FATAL: Infrastructure initialization failed and required objects are nil.")
	}

	// --- 3. Dependency Injection ---
	repo := repository.NewPlanRepository(dbConn)
	planService := service.NewPlanService(repo, producerConn)
	planHandler := api.NewPlanHandler(planService)

	// --- 4. Router Setup ---
	r := mux.NewRouter()
	r.HandleFunc("/v1/plans", planHandler.CreatePlan).Methods("POST")
	r.HandleFunc("/v1/customers/{customerId}/subscription/activate", planHandler.ActivatePlan).Methods("POST")
	r.HandleFunc("/v1/customers/{customerId}/subscription/plan", planHandler.ChangePlan).Methods("PUT")
	r.HandleFunc("/v1/customers/{customerId}/subscription", planHandler.GetSubscription).Methods("GET")

	// Health Check
	r.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Status: OK"))
	})

	// --- 5. Start Server ---
	srv := &http.Server{
		Handler:      r,
		Addr:         port,
		WriteTimeout: 15 * time.Second,
		ReadTimeout:  15 * time.Second,
	}

	log.Printf("🚀 Starting Customer Plan Microservice on %s", port)
	if listenErr := srv.ListenAndServe(); listenErr != nil && listenErr != http.ErrServerClosed {
		log.Fatalf("FATAL: Server failed to start: %v", listenErr)
	}
}
