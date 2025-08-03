package billitem

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"encore.dev/et"
	"encore.dev/storage/sqldb"

	"encore.app/billing/bill"
)

func setupTestDB(t *testing.T) (testDB *sqldb.Database) {
	// Clean up any existing test data
	ctx := context.Background()
	testDB, err := et.NewTestDatabase(ctx, "billing")
	if err != nil {
		t.Fatalf("Failed to set up test database: %v", err)
	} else {
		fmt.Println("Test database set up successfully")
	}

	return
}

// getBillService returns the bill service for creating bills in tests
func getBillService(testDB *sqldb.Database) bill.Service {
	billRepo := bill.GetRepository(testDB)
	return bill.GetService(billRepo)
}

// createTestBill creates a bill for use in bill item tests
func createTestBill(t *testing.T, billService bill.Service, userID string) bill.Bill {
	t.Helper()
	ctx := context.Background()

	createParams := bill.CreateParams{
		UserID:   userID,
		Currency: "USD",
	}

	created, err := billService.Create(ctx, createParams)
	if err != nil {
		t.Fatalf("Failed to create test bill: %v", err)
	}

	return created
}

func TestPgRepository_Create(t *testing.T) {
	testDB := setupTestDB(t)
	repo := GetRepository(testDB)
	billService := getBillService(testDB)
	ctx := context.Background()

	// Setup: Create a valid bill first
	testBill := createTestBill(t, billService, "550e8400-e29b-41d4-a716-446655440000")

	// Test data
	now := time.Now()
	data := json.RawMessage(`{"product": "Widget A", "quantity": 5}`)

	billItem := BillItem{
		BillID:     testBill.ID, // Use the created bill's ID
		Amount:     25.50,
		Currency:   "USD",
		RecordedAt: now,
		Format:     "product",
		Data:       data,
	}

	// Execute
	result, err := repo.Create(ctx, billItem)

	// Assert
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	if result.ID == "" {
		t.Errorf("Expected ID to be generated, got empty string")
	}

	if result.BillID != testBill.ID {
		t.Errorf("Expected BillID to be '%s', got '%s'", testBill.ID, result.BillID)
	}

	if result.Amount != 25.50 {
		t.Errorf("Expected Amount to be 25.50, got %f", result.Amount)
	}

	if result.Currency != "USD" {
		t.Errorf("Expected Currency to be 'USD', got '%s'", result.Currency)
	}

	if result.Format != "product" {
		t.Errorf("Expected Format to be 'product', got '%s'", result.Format)
	}

	if string(result.Data) != string(data) {
		t.Errorf("Expected Data to be %s, got %s", string(data), string(result.Data))
	}
}

func TestPgRepository_Get(t *testing.T) {
	testDB := setupTestDB(t)
	repo := GetRepository(testDB)
	billService := getBillService(testDB)
	ctx := context.Background()

	// Setup: Create a valid bill first
	testBill := createTestBill(t, billService, "6ba7b810-9dad-11d1-80b4-00c04fd430c8")

	// Setup: Create a bill item first
	now := time.Now()
	data := json.RawMessage(`{"service": "Consultation", "hours": 2}`)

	billItem := BillItem{
		BillID:     testBill.ID, // Use the created bill's ID
		Amount:     150.00,
		Currency:   "USD",
		RecordedAt: now,
		Format:     "service",
		Data:       data,
	}

	created, err := repo.Create(ctx, billItem)
	if err != nil {
		t.Fatalf("Setup failed: %v", err)
	}

	// Execute
	result, found, err := repo.Get(ctx, created.ID)

	// Assert
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}

	if !found {
		t.Fatalf("Expected bill item to be found, got false")
	}

	if result.ID != created.ID {
		t.Errorf("Expected ID to be '%s', got '%s'", created.ID, result.ID)
	}

	if result.BillID != testBill.ID {
		t.Errorf("Expected BillID to be '%s', got '%s'", testBill.ID, result.BillID)
	}

	if result.Amount != 150.00 {
		t.Errorf("Expected Amount to be 150.00, got %f", result.Amount)
	}

	if result.Currency != "USD" {
		t.Errorf("Expected Currency to be 'USD', got '%s'", result.Currency)
	}

	if result.Format != "service" {
		t.Errorf("Expected Format to be 'service', got '%s'", result.Format)
	}
}

func TestPgRepository_Get_NotFound(t *testing.T) {
	testDB := setupTestDB(t)
	repo := GetRepository(testDB)
	ctx := context.Background()

	// Execute
	_, found, err := repo.Get(ctx, "550e8400-e29b-41d4-a716-446655440001")

	// Assert
	if err != nil {
		t.Fatalf("Expected no error for non-existent ID, got: %v", err)
	}

	if found {
		t.Errorf("Expected bill item not to be found, got true")
	}
}

func TestPgRepository_Search(t *testing.T) {
	testDB := setupTestDB(t)
	repo := GetRepository(testDB)
	billService := getBillService(testDB)
	ctx := context.Background()

	// Setup: Create valid bills first
	testBill1 := createTestBill(t, billService, "f47ac10b-58cc-4372-a567-0e02b2c3d479")
	testBill2 := createTestBill(t, billService, "6ba7b811-9dad-11d1-80b4-00c04fd430c8")

	// Setup: Create multiple bill items
	now := time.Now()

	billItems := []BillItem{
		{
			BillID:     testBill1.ID, // Use created bill ID
			Amount:     50.00,
			Currency:   "USD",
			RecordedAt: now.Add(-2 * time.Hour),
			Format:     "product",
			Data:       json.RawMessage(`{"item": "Widget A"}`),
		},
		{
			BillID:     testBill1.ID, // Use created bill ID
			Amount:     75.00,
			Currency:   "USD",
			RecordedAt: now.Add(-1 * time.Hour),
			Format:     "service",
			Data:       json.RawMessage(`{"item": "Consultation"}`),
		},
		{
			BillID:     testBill2.ID, // Use created bill ID
			Amount:     100.00,
			Currency:   "EUR",
			RecordedAt: now,
			Format:     "product",
			Data:       json.RawMessage(`{"item": "Widget B"}`),
		},
	}

	for _, item := range billItems {
		_, err := repo.Create(ctx, item)
		if err != nil {
			t.Fatalf("Setup failed: %v", err)
		}
	}

	// Test 1: Search by BillID
	searchParams := SearchParams{
		PageParams: PageParams{Limit: 10, Offset: 0},
		BillID:     testBill1.ID, // Use created bill ID
	}

	results, total, err := repo.Search(ctx, searchParams)
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}

	if total != 2 {
		t.Errorf("Expected total to be 2, got %d", total)
	}

	if len(results) != 2 {
		t.Errorf("Expected 2 results, got %d", len(results))
	}

	// Verify all results belong to testBill1.ID
	for _, result := range results {
		if result.BillID != testBill1.ID {
			t.Errorf("Expected all results to have BillID '%s', got '%s'", testBill1.ID, result.BillID)
		}
	}

	// Test 2: Search by Currency
	searchParams = SearchParams{
		PageParams: PageParams{Limit: 10, Offset: 0},
		Currency:   "USD",
	}

	_, total, err = repo.Search(ctx, searchParams)
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}

	if total != 2 {
		t.Errorf("Expected total to be 2 for USD currency, got %d", total)
	}

	// Test 3: Search by Format
	searchParams = SearchParams{
		PageParams: PageParams{Limit: 10, Offset: 0},
		Format:     "product",
	}

	_, total, err = repo.Search(ctx, searchParams)
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}

	if total != 2 {
		t.Errorf("Expected total to be 2 for product format, got %d", total)
	}

	// Test 4: Search with amount filters
	amountGreater := 60.0
	searchParams = SearchParams{
		PageParams:        PageParams{Limit: 10, Offset: 0},
		AmountGreaterThan: &amountGreater,
	}

	_, total, err = repo.Search(ctx, searchParams)
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}

	if total != 2 {
		t.Errorf("Expected total to be 2 for amount > 60, got %d", total)
	}

	// Test 5: Search with pagination
	searchParams = SearchParams{
		PageParams: PageParams{Limit: 1, Offset: 0},
	}

	results, total, err = repo.Search(ctx, searchParams)
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}

	if total != 3 {
		t.Errorf("Expected total to be 3, got %d", total)
	}

	if len(results) != 1 {
		t.Errorf("Expected 1 result due to limit, got %d", len(results))
	}
}

func TestPgRepository_Update(t *testing.T) {
	testDB := setupTestDB(t)
	repo := GetRepository(testDB)
	billService := getBillService(testDB)
	ctx := context.Background()

	// Setup: Create a valid bill first
	testBill := createTestBill(t, billService, "f47ac10b-58cc-4372-a567-0e02b2c3d480")

	// Setup: Create a bill item first
	now := time.Now()
	billItem := BillItem{
		BillID:     testBill.ID, // Use created bill ID
		Amount:     100.00,
		Currency:   "USD",
		RecordedAt: now,
		Format:     "product",
		Data:       json.RawMessage(`{"initial": true}`),
	}

	created, err := repo.Create(ctx, billItem)
	if err != nil {
		t.Fatalf("Setup failed: %v", err)
	}

	// Execute: Update the bill item
	newAmount := 125.00
	newCurrency := "EUR"
	newData := json.RawMessage(`{"updated": true, "final": "yes"}`)

	updateParams := RepositoryUpdateParams{
		Amount:   &newAmount,
		Currency: &newCurrency,
		Data:     newData,
	}

	result, err := repo.Update(ctx, created.ID, updateParams)

	// Assert
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}

	if result.ID != created.ID {
		t.Errorf("Expected ID to remain '%s', got '%s'", created.ID, result.ID)
	}

	if result.Amount != 125.00 {
		t.Errorf("Expected Amount to be 125.00, got %f", result.Amount)
	}

	if result.Currency != "EUR" {
		t.Errorf("Expected Currency to be 'EUR', got '%s'", result.Currency)
	}

	// Test parsing the updated data
	var dataMap map[string]interface{}
	err = result.ParseData(&dataMap)
	if err != nil {
		t.Errorf("Failed to parse data: %v", err)
	}

	if dataMap["updated"] != true {
		t.Errorf("Expected data.updated to be true, got %v", dataMap["updated"])
	}

	if dataMap["final"] != "yes" {
		t.Errorf("Expected data.final to be 'yes', got %v", dataMap["final"])
	}
}

func TestPgRepository_Update_EmptyParams(t *testing.T) {
	testDB := setupTestDB(t)
	repo := GetRepository(testDB)
	billService := getBillService(testDB)
	ctx := context.Background()

	// Setup: Create a valid bill first
	testBill := createTestBill(t, billService, "6ba7b812-9dad-11d1-80b4-00c04fd430c8")

	// Setup: Create a bill item first
	now := time.Now()
	billItem := BillItem{
		BillID:     testBill.ID, // Use created bill ID
		Amount:     80.00,
		Currency:   "USD",
		RecordedAt: now,
		Format:     "service",
		Data:       json.RawMessage(`{"test": true}`),
	}

	created, err := repo.Create(ctx, billItem)
	if err != nil {
		t.Fatalf("Setup failed: %v", err)
	}

	// Execute: Update with empty params
	updateParams := RepositoryUpdateParams{}
	result, err := repo.Update(ctx, created.ID, updateParams)

	// Assert: Should return the original bill item unchanged
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}

	if result.Amount != 80.00 {
		t.Errorf("Expected Amount to remain 80.00, got %f", result.Amount)
	}

	if result.Currency != "USD" {
		t.Errorf("Expected Currency to remain 'USD', got '%s'", result.Currency)
	}

	if result.Format != "service" {
		t.Errorf("Expected Format to remain 'service', got '%s'", result.Format)
	}
}

func TestPgRepository_Update_NotFound(t *testing.T) {
	testDB := setupTestDB(t)
	repo := GetRepository(testDB)
	ctx := context.Background()

	// Execute: Try to update non-existent bill item
	newAmount := 100.00
	updateParams := RepositoryUpdateParams{
		Amount: &newAmount,
	}

	_, err := repo.Update(ctx, "550e8400-e29b-41d4-a716-446655440002", updateParams)

	// Assert: Should fail with not found error
	if err == nil {
		t.Errorf("Expected error for non-existent bill item, got nil")
	}
}

func TestPgRepository_Delete(t *testing.T) {
	testDB := setupTestDB(t)
	repo := GetRepository(testDB)
	billService := getBillService(testDB)
	ctx := context.Background()

	// Setup: Create a valid bill first
	testBill := createTestBill(t, billService, "f47ac10b-58cc-4372-a567-0e02b2c3d481")

	// Setup: Create a bill item first
	now := time.Now()
	billItem := BillItem{
		BillID:     testBill.ID, // Use created bill ID
		Amount:     45.00,
		Currency:   "USD",
		RecordedAt: now,
		Format:     "product",
		Data:       json.RawMessage(`{"delete": true}`),
	}

	created, err := repo.Create(ctx, billItem)
	if err != nil {
		t.Fatalf("Setup failed: %v", err)
	}

	// Execute: Delete the bill item
	err = repo.Delete(ctx, created.ID)

	// Assert
	if err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	// Verify the bill item is actually deleted
	_, found, err := repo.Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("Expected no error when getting deleted bill item, got: %v", err)
	}

	if found {
		t.Errorf("Expected bill item to not be found after deletion, got found=true")
	}
}

func TestPgRepository_Delete_NotFound(t *testing.T) {
	testDB := setupTestDB(t)
	repo := GetRepository(testDB)
	ctx := context.Background()

	// Execute: Try to delete non-existent bill item
	err := repo.Delete(ctx, "550e8400-e29b-41d4-a716-446655440002")

	// Assert: Delete should succeed even if bill item doesn't exist (idempotent)
	if err != nil {
		t.Errorf("Expected no error for deleting non-existent bill item, got: %v", err)
	}
}
