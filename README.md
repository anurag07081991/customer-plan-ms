# 📝 Customer Plan Management Microservice (CPMS)

## 🌟 Project Overview

The Customer Plan Management Microservice (CPMS) is a critical component of the Rakuten Mobile BSS (Business Support System) platform. It is responsible for the **customer mobile plan lifecycle**, including activation, modification, and retrieval of subscription details.

Built in **Golang (Go 1.21+)**, the service is architected for **high concurrency** and **decoupling**, relying on PostgreSQL for transactional integrity and Apache Kafka for reliable asynchronous communication with downstream BSS systems (Billing, Inventory).

### Key Deliverables
* **Production-Ready Go Code:** Layered architecture using `net/http`/`mux`, interfaces, and proper error handling.
* **Distributed Systems Handling:** Integration with PostgreSQL and Kafka (event publishing).
* **System Design:** Comprehensive architecture and schema details provided within the code structure.

---
## 🏛️ System Architecture and Technology Stack

The service is designed using the Microservices pattern to ensure scalability and resilience.

| Component | Technology | Role |
| :--- | :--- | :--- |
| **Microservice (CPMS)** | **Go 1.21+** | REST API endpoints, business logic, persistence layer. |
| **Database** | **PostgreSQL** | Primary persistent store for transactional data (Plans, Subscriptions). |
| **Messaging Bus** | **Apache Kafka** | Asynchronous event streaming for decoupled communication (`PLAN_ACTIVATED`, `PLAN_CHANGED` events). |
| **Deployment** | **Docker Compose** | Orchestration for local development environment. |

---

## 🛠️ Local Setup and Prerequisites

To run and test this project, you need the following tools installed:

1.  **Go (1.21 or later)**
2.  **Git**
3.  **Docker Desktop** (Required to run the database and Kafka containers).
    * *Note: Use the modern `docker compose` command structure.*

### 1. Initialize Go Module

Navigate to the project root (`customer-plan-ms`) and run `go mod tidy` to resolve dependencies, including the local module paths defined in `go.mod`.

```bash
go mod tidy

Build the Go Binary
go build -o cpms ./cmd/server

Running the Project

1. Start the stack:
docker compose up --build

2. Verification
Wait for the service logs to confirm connectivity:

✅ Connected to PostgreSQL.

✅ Initialized Kafka Producer.

🚀 Starting Customer Plan Microservice on :8080

Scenario 1: Activate Plan (Core Function)
Creates a new subscription record and publishes the PLAN_ACTIVATED event.

CUSTOMER_ID="9a8b7c6d-5e4f-3a2b-1c0d-9e8f7a6b5c4d"
DEFAULT_PLAN_ID="a1b2c3d4-e5f6-7890-1234-567890abcdef"

echo "--- 1. ACTIVATE PLAN ---"
curl -X POST http://localhost:8080/v1/customers/$CUSTOMER_ID/subscription/activate \
-H "Content-Type: application/json" \
-d '{
    "plan_id": "'$DEFAULT_PLAN_ID'"
}'

Scenario 2: Change Plan
Updates the existing active subscription to a new plan ID and publishes the PLAN_CHANGED event.

NEW_PLAN_ID="f1e2d3c4-b5a6-7890-1122-334455667788"

echo "--- 2. CHANGE PLAN ---"
# Note: Ensure the NEW_PLAN_ID is created first (or use the one created in the previous setup steps)
curl -X PUT http://localhost:8080/v1/customers/$CUSTOMER_ID/subscription/plan \
-H "Content-Type: application/json" \
-d '{
    "new_plan_id": "'$NEW_PLAN_ID'"
}'

Scenario 3: Get Active Subscription (Verification)
Retrieves the current active plan for the customer.

echo "--- 3. VERIFY SUBSCRIPTION ---"
curl -X GET http://localhost:8080/v1/customers/$CUSTOMER_ID/subscription