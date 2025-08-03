package bill

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"encore.dev/et"
	"encore.dev/storage/sqldb"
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

func TestPgRepository_Create(t *testing.T) {
	testDB := setupTestDB(t)
	repo := GetRepository(testDB)
	ctx := context.Background()

	// Test data
	now := time.Now()
	meta := json.RawMessage(`{"key": "value", "number": 42}`)

	bill := Bill{
		UserID:   "550e8400-e29b-41d4-a716-446655440000",
		Total:    floatPtr(100.50),
		Currency: "USD",
		Status:   "pending",
		Meta:     meta,
		OpenedAt: now,
	}

	// Execute
	result, err := repo.Create(ctx, bill)

	// Assert
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	if result.ID == "" {
		t.Errorf("Expected ID to be generated, got empty string")
	}

	if result.UserID != "550e8400-e29b-41d4-a716-446655440000" {
		t.Errorf("Expected UserID to be '550e8400-e29b-41d4-a716-446655440000', got '%s'", result.UserID)
	}

	if result.Total == nil || *result.Total != 100.50 {
		t.Errorf("Expected Total to be 100.50, got %v", result.Total)
	}

	if result.Currency != "USD" {
		t.Errorf("Expected Currency to be 'USD', got '%s'", result.Currency)
	}

	if result.Status != "pending" {
		t.Errorf("Expected Status to be 'pending', got '%s'", result.Status)
	}

	if string(result.Meta) != string(meta) {
		t.Errorf("Expected Meta to be %s, got %s", string(meta), string(result.Meta))
	}
}

func TestPgRepository_Get(t *testing.T) {
	testDB := setupTestDB(t)
	repo := GetRepository(testDB)
	ctx := context.Background()

	// Setup: Create a bill first
	now := time.Now()
	meta := json.RawMessage(`{"test": true}`)

	bill := Bill{
		UserID:   "6ba7b810-9dad-11d1-80b4-00c04fd430c8",
		Total:    floatPtr(200.00),
		Currency: "USD",
		Status:   "completed",
		Meta:     meta,
		OpenedAt: now,
	}

	created, err := repo.Create(ctx, bill)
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
		t.Fatalf("Expected bill to be found, got false")
	}

	if result.ID != created.ID {
		t.Errorf("Expected ID to be '%s', got '%s'", created.ID, result.ID)
	}

	if result.UserID != "6ba7b810-9dad-11d1-80b4-00c04fd430c8" {
		t.Errorf("Expected UserID to be '6ba7b810-9dad-11d1-80b4-00c04fd430c8', got '%s'", result.UserID)
	}

	if result.Total == nil || *result.Total != 200.00 {
		t.Errorf("Expected Total to be 200.00, got %v", result.Total)
	}

	if result.Currency != "USD" {
		t.Errorf("Expected Currency to be 'USD', got '%s'", result.Currency)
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
		t.Errorf("Expected bill not to be found, got true")
	}
}

func TestPgRepository_Search(t *testing.T) {
	testDB := setupTestDB(t)
	repo := GetRepository(testDB)
	ctx := context.Background()

	// Setup: Create multiple bills
	now := time.Now()

	bills := []Bill{
		{
			UserID:   "f47ac10b-58cc-4372-a567-0e02b2c3d479",
			Total:    floatPtr(100.00),
			Currency: "USD",
			Status:   "pending",
			Meta:     json.RawMessage(`{"order": 1}`),
			OpenedAt: now.Add(-2 * time.Hour),
		},
		{
			UserID:   "f47ac10b-58cc-4372-a567-0e02b2c3d479",
			Total:    floatPtr(200.00),
			Currency: "USD",
			Status:   "completed",
			Meta:     json.RawMessage(`{"order": 2}`),
			OpenedAt: now.Add(-1 * time.Hour),
		},
		{
			UserID:   "6ba7b811-9dad-11d1-80b4-00c04fd430c8",
			Total:    floatPtr(300.00),
			Currency: "EUR",
			Status:   "pending",
			Meta:     json.RawMessage(`{"order": 3}`),
			OpenedAt: now,
		},
	}

	for _, bill := range bills {
		_, err := repo.Create(ctx, bill)
		if err != nil {
			t.Fatalf("Setup failed: %v", err)
		}
	}

	// Test 1: Search by UserID
	searchParams := SearchParams{
		PageParams: PageParams{Limit: 10, Offset: 0},
		UserID:     "f47ac10b-58cc-4372-a567-0e02b2c3d479",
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

	// Test 2: Search by Status
	searchParams = SearchParams{
		PageParams: PageParams{Limit: 10, Offset: 0},
		Status:     "pending",
	}

	_, total, err = repo.Search(ctx, searchParams)
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}

	if total != 2 {
		t.Errorf("Expected total to be 2, got %d", total)
	}

	// Test 3: Search with pagination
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
	ctx := context.Background()

	// Setup: Create a bill first
	now := time.Now()
	bill := Bill{
		UserID:   "f47ac10b-58cc-4372-a567-0e02b2c3d480",
		Total:    floatPtr(150.00),
		Currency: "USD",
		Status:   "pending",
		Meta:     json.RawMessage(`{"initial": true}`),
		OpenedAt: now,
	}

	created, err := repo.Create(ctx, bill)
	if err != nil {
		t.Fatalf("Setup failed: %v", err)
	}

	// Execute: Update the bill
	closedAt := now.Add(1 * time.Hour)
	updateParams := UpdateParams{
		Total:    floatPtr(175.00),
		Status:   "completed",
		Meta:     map[string]interface{}{"updated": true, "final": "yes"},
		ClosedAt: &closedAt,
	}

	result, err := repo.Update(ctx, created.ID, updateParams)

	// Assert
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}

	if result.ID != created.ID {
		t.Errorf("Expected ID to remain '%s', got '%s'", created.ID, result.ID)
	}

	if result.Total == nil || *result.Total != 175.00 {
		t.Errorf("Expected Total to be 175.00, got %v", result.Total)
	}

	if result.Status != "completed" {
		t.Errorf("Expected Status to be 'completed', got '%s'", result.Status)
	}

	if result.ClosedAt == nil {
		t.Errorf("Expected ClosedAt to be set, got nil")
	}

	// Test parsing the updated meta
	var metaData map[string]interface{}
	err = result.ParseMeta(&metaData)
	if err != nil {
		t.Errorf("Failed to parse meta: %v", err)
	}

	if metaData["updated"] != true {
		t.Errorf("Expected meta.updated to be true, got %v", metaData["updated"])
	}
}

func TestPgRepository_Update_EmptyParams(t *testing.T) {
	testDB := setupTestDB(t)
	repo := GetRepository(testDB)
	ctx := context.Background()

	// Setup: Create a bill first
	now := time.Now()
	bill := Bill{
		UserID:   "6ba7b812-9dad-11d1-80b4-00c04fd430c8",
		Total:    floatPtr(100.00),
		Currency: "USD",
		Status:   "pending",
		Meta:     json.RawMessage(`{"test": true}`),
		OpenedAt: now,
	}

	created, err := repo.Create(ctx, bill)
	if err != nil {
		t.Fatalf("Setup failed: %v", err)
	}

	// Execute: Update with empty params
	updateParams := UpdateParams{}
	result, err := repo.Update(ctx, created.ID, updateParams)

	// Assert: Should return the original bill unchanged
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}

	if result.Total == nil || *result.Total != 100.00 {
		t.Errorf("Expected Total to remain 100.00, got %v", result.Total)
	}

	if result.Status != "pending" {
		t.Errorf("Expected Status to remain 'pending', got '%s'", result.Status)
	}
}

func TestPgRepository_Delete(t *testing.T) {
	setupTestDB(t)
	testDB := setupTestDB(t)
	repo := GetRepository(testDB)
	ctx := context.Background()

	// Setup: Create a bill first
	now := time.Now()
	bill := Bill{
		UserID:   "f47ac10b-58cc-4372-a567-0e02b2c3d481",
		Total:    floatPtr(50.00),
		Currency: "USD",
		Status:   "pending",
		Meta:     json.RawMessage(`{"delete": true}`),
		OpenedAt: now,
	}

	created, err := repo.Create(ctx, bill)
	if err != nil {
		t.Fatalf("Setup failed: %v", err)
	}

	// Execute: Delete the bill
	err = repo.Delete(ctx, created.ID)

	// Assert
	if err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	// Verify the bill is actually deleted
	_, found, err := repo.Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("Expected no error when getting deleted bill, got: %v", err)
	}

	if found {
		t.Errorf("Expected bill to not be found after deletion, got found=true")
	}
}

func TestPgRepository_Delete_NotFound(t *testing.T) {
	setupTestDB(t)
	testDB := setupTestDB(t)
	repo := GetRepository(testDB)
	ctx := context.Background()

	// Execute: Try to delete non-existent bill
	err := repo.Delete(ctx, "550e8400-e29b-41d4-a716-446655440002")

	// Assert
	if err != nil {
		t.Errorf("Delete failed for non-existent ID, got error: %v", err)
	}
}

// Helper function to create float64 pointer
func floatPtr(f float64) *float64 {
	return &f
}
