# Billing Project - A Comprehensive Fees API with Temporal Workflows

This project is a solution to a coding challenge that demonstrates building a billing system using [Encore.dev](https://encore.dev) for the backend API framework and [Temporal](https://temporal.io) for workflow orchestration. The system allows for progressive fee accrual with proper bill lifecycle management and multi-currency support.

## Table of Contents
- [Overview](#overview)
- [Architecture & Design](#architecture--design)
- [Database Design](#database-design)
- [API Endpoints](#api-endpoints)
- [Temporal Workflows](#temporal-workflows)
- [Prerequisites](#prerequisites)
- [Setup & Installation](#setup--installation)
- [Running the Application](#running-the-application)
- [Testing](#testing)
- [API Usage Examples](#api-usage-examples)

## Overview

The Billing Project implements a complete billing lifecycle management system with the following key features:

- **Bill Management**: Create, update, and close bills with proper state management
- **Line Item Management**: Add, update, and delete bill items with validation
- **Multi-Currency Support**: Handle multiple currencies (GEL and USD for sake of simplicity), with provision for future extensions
- **Temporal Workflows**: Automated bill processing with signal-based orchestration
- **PDF Invoice Generation**: Automatic invoice generation upon bill closure
- **Comprehensive Testing**: Unit test coverage for majority of components

## Architecture & Design

The architecture is microservices-oriented, with hero service being the `billing` service that manages all billing-related operations. The other services (like `currency` and `pdf`) are very rudimentary implementations to handle the multi-currency and invoicing capabilities respectively. However, each one is designed to be extensible for future enhancements.

The `billing` service has 2 major entities, **Bill** and **BillItem**.
The directory structures of important files for `Bill` and `BillItem` are shown for illustration below:

### Service Structure
```
billing/
├── bill/                   # Bill domain service
│   ├── model.go           # Bill database entity and some methods on it
│   ├── service.go         # Service interface
│   ├── service_implementation.go # Implementation of the service interface with business logic
│   ├── repository.go      # Repository interface to abstract data access
│   ├── repository_implementation.go
│   ├── dtos.go           # Data transfer objects
│   ├── errors.go           # Domain-specific error definitions
|   ├── meta.go          # Metadata of Bill entity
|   └── status.go         # Bill status constants and validation logic
|
|
├── bill-item/             # Bill item domain service
│   ├── model.go           # BillItem database entity and some methods on it
│   ├── service.go         # Service interface for bill item operations
│   ├── service_implementation.go # Implementation with validation and business rules
│   ├── repository.go      # Repository interface for data access
│   ├── repository_implementation.go # Database operations implementation
│   ├── dtos.go           # Data transfer objects for various contracts
│   ├── format.go         # Format constants and validation logic
│   ├── format_resolution.go # Format resolution and validation logic
│   ├── basic_bill_item.go # BASIC format implementation
│   ├── billable.go       # Billable interface for cost calculations and provision of future extensions
│   └── errors.go         # Domain-specific error definitions
├── temporal/              # Temporal workflow definitions
├── db/                    # Database configuration and migrations
└── billing.go            # Main API endpoints
```

### Key Design Decisions

1. **Repository Pattern**: Data access is abstracted through repository interfaces, making the code testable and database-agnostic.

2. **Service Layer**: Business logic is encapsulated in service layers that orchestrate between repositories and external dependencies.

3. **Temporal Integration**: Long-running business processes are managed through Temporal workflows with signal-based communication.

## Database Design

The system uses PostgreSQL with the following schema:

### Bills Table
```sql
CREATE TABLE bills (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL,
    total DECIMAL(15,2),              -- Calculated from bill items
    currency VARCHAR(10) NOT NULL,    -- GEL, USD
    status VARCHAR(50) NOT NULL,      -- open, closed
    meta JSONB,                       -- Additional metadata (invoice URLs, etc.)
    opened_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    closed_at TIMESTAMPTZ
);
```

### Bill Items Table
```sql
CREATE TABLE bill_items (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    bill_id UUID NOT NULL,
    amount DECIMAL(15,2) NOT NULL,
    currency VARCHAR(10) NOT NULL,
    recorded_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    format VARCHAR(100),              -- identifier for how the bill-item data going to look like. for the time being, one format is implemented, viz. BASIC. However, the system is extensible for future extensions.
    data JSONB,                       -- Format-specific item data
    FOREIGN KEY (bill_id) REFERENCES bills(id) ON DELETE CASCADE
);
```

## API Endpoints

### Bill Management

#### `POST /billing/start`
Creates a new bill and starts the associated Temporal workflow.

**Request:**
```json
{
  "userId": "uuid",
  "currency": "USD"
}
```

**Response:**
```json
{
  "bill": {
    "id": "uuid",
    "userId": "uuid",
    "total": null,
    "currency": "USD",
    "status": "open",
    "openedAt": "2024-01-01T00:00:00Z"
  }
}
```

#### `POST /billing/close`
Closes an active bill, calculates the final total, and generates an invoice.

**Request:**
```json
{
  "billId": "uuid"
}
```

### Bill Item Management

#### `POST /billing/items`
Adds a new line item to an existing open bill.

**Request (Basic Format):**
```json
{
    "billId":"aa152d2a-f6b6-4e05-84e9-ae0b37770a5b",
    "format":"BASIC",
    "data":{
        "sku":"Q-003",
        "name":"Q 003",
        "quantity":5,
        "unitPrice":20,
        "discount":10,
        "currency":"GEL"
    }
}
```

**Supported Formats:**
- **BASIC**: Simple items with SKU, quantity, and unit price

#### `PUT /billing/items/{id}`
Updates an existing bill item (only for open bills).

#### `DELETE /billing/items/{id}`
Removes a bill item from an open bill.

### Query Endpoints

#### `GET /billing/bills/search`
Search and filter bills with pagination support.

**Query Parameters:**
- `userId`: Filter by user ID
- `status`: Filter by bill status (OPEN/CLOSED)
- `limit`: Pagination limit
- `offset`: Pagination offset

#### `GET /billing/bills/{id}`
Retrieve a specific bill by ID with all associated line items.

## Temporal Workflows

### Billing Journey Workflow

The system uses a long-running Temporal workflow that manages the entire billing lifecycle:

#### Workflow Signals
- **BILL-ITEM-WRITE**: Triggered when items are added/updated/deleted
- **BILL-CLOSED**: Triggered when a bill is closed

#### Activities
1. **UpdateBillTotal**: Recalculates bill total from all line items
2. **GenerateBillInvoice**: Creates PDF invoice and updates bill metadata

#### Workflow Behavior
```
┌─────────────────┐
│   Bill Created  │
└─────────┬───────┘
          │
          ▼
┌─────────────────┐
│ Workflow Started│◄─── Listens for signals
└─────────┬───────┘
          │
          ▼
┌─────────────────┐
│ Item Added/     │
│ Updated/Deleted │──── Triggers UpdateBillTotal
└─────────┬───────┘
          │
          ▼
┌─────────────────┐
│  Bill Closed    │──── Triggers GenerateBillInvoice
└─────────┬───────┘
          │
          ▼
┌─────────────────┐
│ Workflow Ended  │
└─────────────────┘
```

## Prerequisites

Before running this project, ensure you have the following installed:

### 1. Docker Desktop
Docker is required for running PostgreSQL and other services.

- **Installation**: [Get Docker Desktop](https://www.docker.com/products/docker-desktop/)
- **Verification**: Run `docker --version` to confirm installation
- **Start Docker**: Ensure Docker Desktop is running (you should see the Docker icon in your system tray)

### 2. Encore.dev CLI
Encore is the backend framework powering this application.

- **Installation (macOS with Homebrew)**:
  ```bash
  brew install encoredev/tap/encore
  ```
- **Verification**: Run `encore version` to confirm installation
- **Documentation**: [Encore Installation Guide](https://encore.dev/docs/install)

### 3. Temporalite
Temporalite is a lightweight distribution of Temporal for local development.

- **Clone and Build**:
  ```bash
  git clone https://github.com/temporalio/temporalite-archived.git
  cd temporalite-archived 
  go build -o dist/temporalite ./cmd/temporalite 
  ./dist/temporalite start --namespace default
  ```
  The last command will start Temporalite with the default namespace. Make sure to run it in a separate terminal window.
- **Optional - Run Tests**:
  ```bash
  go test ./...
  ```
- **Documentation**: [Temporalite GitHub Repository](https://github.com/temporalio/temporalite)

### 4. Go (if not already installed)
- **Installation**: [Go Installation Guide](https://golang.org/doc/install)

## Setup & Installation

### 1. Clone the Repository
```bash
git clone https://github.com/NabeelQaiser/billing-project.git
cd billing-project
```

### 2. Install Dependencies
```bash
go mod download
```

### 3. Start Temporalite (if not already started)
In a separate terminal window:
```bash
cd /path/to/temporalite # the path where you build temporalite
./temporalite start --namespace default
```

This will start:
- Temporal Server on port 7233
- Temporal Web UI on port 8233

### 4. Verify Temporal Connection
Visit [http://localhost:8233](http://localhost:8233) to access the Temporal Web UI.

## Running the Application

### 1. Run Tests
Before starting the application, run the test suite to ensure everything is working correctly:

```bash
encore test ./... -v
```

This will run all unit tests with verbose output.

### 2. Start the Application
```bash
encore run
```

This command will:
- Start the Encore development server
- Set up the PostgreSQL database with migrations
- Start all services and API endpoints
- Display the local API base URL (typically `http://localhost:4000`)

### 3. Access the Encore Development Dashboard
Once running, Encore provides a beautiful development dashboard at:
- **Local Dashboard**: The URL will be displayed in the terminal after running `encore run`
- **API Explorer**: Interactive API documentation and testing interface
- **Service Map**: Visual representation of your services and their dependencies
- **Logs**: Real-time application logs and request tracing

## Testing

### Unit Tests
The project includes comprehensive unit tests for all components:

```bash
# Run all tests
encore test ./... -v

# Run tests for specific package
encore test ./billing/bill -v
encore test ./billing/bill-item -v

```

## API Usage Examples

### Creating and Managing a Bill

1. **Create a new bill**:
```bash
curl -X POST http://localhost:4000/billing/start \
  -H "Content-Type: application/json" \
  -d '{
    "userId": "123e4567-e89b-12d3-a456-426614174000",
    "currency": "USD"
  }'
```

2. **Add line items**:
```bash
curl -X POST http://localhost:4000/billing/items \
  -H "Content-Type: application/json" \
  -d '{
    "billId": "your-bill-id",
    "format": "BASIC",
    "data": {
      "sku": "PROD-001",
      "quantity": 1,
      "unitPrice": 99.99,
      "currency": "USD",
      "name": "Premium software license"
    }
  }'
```

3. **Close the bill**:
```bash
curl -X POST http://localhost:4000/billing/close \
  -H "Content-Type: application/json" \
  -d '{
    "billId": "your-bill-id"
  }'
```

### Querying Bills

**Search bills**:
```bash
curl "http://localhost:4000/billing/bills/search?userId=123e4567-e89b-12d3-a456-426614174000&status=open&limit=10"
```

**Get specific bill**:
```bash
curl "http://localhost:4000/billing/bills/your-bill-id"
```

## Key Features Demonstrated

### 1. Progressive Fee Accrual
- Bills start in an "open" state allowing unlimited line item additions
- Each item addition triggers a Temporal signal to update the total
- Real-time bill total calculation and persistence

### 2. Multi-Currency Support
- Native support for GEL and USD currencies
- Consistent currency handling across all operations

### 3. Temporal Workflow Integration
- Long-running workflows manage bill lifecycle
- Signal-based communication for real-time updates
- Reliable invoice generation upon bill closure

### 4. Invoice Generation
- Automatic PDF invoice creation when bills are closed
- Invoices stored locally and referenced in bill metadata
- Comprehensive invoice details including all line items

### 5. Robust Error Handling
- Validation prevents adding items to closed bills
- Comprehensive error responses
