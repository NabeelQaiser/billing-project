package bill

import (
	"context"
	"testing"
	"time"

	"encore.dev/et"
)

func setupTestService(t *testing.T) Service {
	// Set up test database
	ctx := context.Background()
	testDB, err := et.NewTestDatabase(ctx, "billing")
	if err != nil {
		t.Fatalf("Failed to set up test database: %v", err)
	}

	// Get repository instance using the provider
	repo := GetRepository(testDB)

	//service instance using the provider
	service := GetService(repo)

	return service
}

func TestService_Create(t *testing.T) {
	service := setupTestService(t)
	ctx := context.Background()

	// Test data
	createParams := CreateParams{
		UserID: "550e8400-e29b-41d4-a716-446655440000",
		Currency: "USD",
	}

	// Execute
	result, err := service.Create(ctx, createParams)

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

	if result.Status != StatusOpen.String() {
		t.Errorf("Expected Status to be '%s', got '%s'", StatusOpen.String(), result.Status)
	}

	if result.Total != nil {
		t.Errorf("Expected Total to be nil (default), got %v", result.Total)
	}
}

func TestService_Create_ValidationError(t *testing.T) {
	service := setupTestService(t)
	ctx := context.Background()

	// Test data with invalid UserID (empty)
	createParams := CreateParams{
		UserID: "",

	}

	// Execute
	_, err := service.Create(ctx, createParams)

	// Assert - should fail validation
	if err == nil {
		t.Errorf("Expected validation error for empty UserID, got nil")
	}
}

func TestService_Get(t *testing.T) {
	service := setupTestService(t)
	ctx := context.Background()

	// Setup: Create a bill first
	createParams := CreateParams{
		UserID: "6ba7b810-9dad-11d1-80b4-00c04fd430c8",
		Currency: "USD",
	}

	created, err := service.Create(ctx, createParams)
	if err != nil {
		t.Fatalf("Setup failed: %v", err)
	}

	// Execute
	result, found, err := service.Get(ctx, created.ID)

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
}

func TestService_Get_NotFound(t *testing.T) {
	service := setupTestService(t)
	ctx := context.Background()

	// Execute
	_, found, err := service.Get(ctx, "550e8400-e29b-41d4-a716-446655440001")

	// Assert
	if err != nil {
		t.Fatalf("Expected no error for non-existent ID, got: %v", err)
	}

	if found {
		t.Errorf("Expected bill not to be found, got true")
	}
}

func TestService_Search(t *testing.T) {
	service := setupTestService(t)
	ctx := context.Background()

	// Setup: Create multiple bills
	userID1 := "f47ac10b-58cc-4372-a567-0e02b2c3d479"
	userID2 := "6ba7b811-9dad-11d1-80b4-00c04fd430c8"

	createParams := []CreateParams{
		{UserID: userID1, Currency: "USD"},
		{UserID: userID1, Currency: "USD"},
		{UserID: userID2, Currency: "USD"},
	}

	for _, params := range createParams {
		_, err := service.Create(ctx, params)
		if err != nil {
			t.Fatalf("Setup failed: %v", err)
		}
	}

	// Test 1: Search by UserID
	searchParams := SearchParams{
		PageParams: PageParams{Limit: 10, Offset: 0},
		UserID:     userID1,
	}

	results, total, err := service.Search(ctx, searchParams)
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}

	if total != 2 {
		t.Errorf("Expected total to be 2, got %d", total)
	}

	if len(results) != 2 {
		t.Errorf("Expected 2 results, got %d", len(results))
	}

	// Verify all results belong to userID1
	for _, result := range results {
		if result.UserID != userID1 {
			t.Errorf("Expected all results to have UserID '%s', got '%s'", userID1, result.UserID)
		}
	}

	// Test 2: Search with pagination
	searchParams = SearchParams{
		PageParams: PageParams{Limit: 1, Offset: 0},
	}

	results, total, err = service.Search(ctx, searchParams)
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}

	if total != 3 {
		t.Errorf("Expected total to be 3, got %d", total)
	}

	if len(results) != 1 {
		t.Errorf("Expected 1 result due to limit, got %d", len(results))
	}

	// Test 3: Search with offset
	searchParams = SearchParams{
		PageParams: PageParams{Limit: 10, Offset: 1},
	}

	results, total, err = service.Search(ctx, searchParams)
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}

	if total != 3 {
		t.Errorf("Expected total to be 3, got %d", total)
	}

	if len(results) != 2 {
		t.Errorf("Expected 2 results with offset 1, got %d", len(results))
	}
}

func TestService_Update(t *testing.T) {
	service := setupTestService(t)
	ctx := context.Background()

	// Setup: Create a bill first
	createParams := CreateParams{
		UserID: "f47ac10b-58cc-4372-a567-0e02b2c3d480",
		Currency: "USD",
	}

	created, err := service.Create(ctx, createParams)
	if err != nil {
		t.Fatalf("Setup failed: %v", err)
	}

	// Execute: Update the bill
	now := time.Now()
	closedAt := now.Add(1 * time.Hour)
	updateParams := UpdateParams{
		Total:    floatPtr(175.00),
		Status:   StatusClosed.String(),
		Meta:     map[string]interface{}{"updated": true, "final": "yes"},
		ClosedAt: &closedAt,
	}

	result, err := service.Update(ctx, created.ID, updateParams)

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

	if result.Status != StatusClosed.String() {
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

	if metaData["final"] != "yes" {
		t.Errorf("Expected meta.final to be 'yes', got %v", metaData["final"])
	}
}

func TestService_Update_EmptyParams(t *testing.T) {
	service := setupTestService(t)
	ctx := context.Background()

	// Setup: Create a bill first
	createParams := CreateParams{
		UserID: "6ba7b812-9dad-11d1-80b4-00c04fd430c8",
		Currency: "USD",
	}

	created, err := service.Create(ctx, createParams)
	if err != nil {
		t.Fatalf("Setup failed: %v", err)
	}

	// Execute: Update with empty params
	updateParams := UpdateParams{}
	result, err := service.Update(ctx, created.ID, updateParams)

	// Assert: Should return the original bill unchanged
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}

	if result.ID != created.ID {
		t.Errorf("Expected ID to remain '%s', got '%s'", created.ID, result.ID)
	}

	if result.UserID != created.UserID {
		t.Errorf("Expected UserID to remain '%s', got '%s'", created.UserID, result.UserID)
	}

	// Should be the same as original
	if result.Total != created.Total {
		t.Errorf("Expected Total to remain unchanged")
	}

	if result.Status != created.Status {
		t.Errorf("Expected Status to remain unchanged")
	}
}

func TestService_Update_InvalidStatus(t *testing.T) {
	service := setupTestService(t)
	ctx := context.Background()

	// Setup: Create a bill first
	createParams := CreateParams{
		UserID: "f47ac10b-58cc-4372-a567-0e02b2c3d482",
		Currency: "USD",
	}

	created, err := service.Create(ctx, createParams)
	if err != nil {
		t.Fatalf("Setup failed: %v", err)
	}

	// Execute: Try to update with invalid status
	updateParams := UpdateParams{
		Status: "INVALID_STATUS", // This should fail validation
		Total:  floatPtr(100.00),
	}

	_, err = service.Update(ctx, created.ID, updateParams)

	// Assert: Should fail with validation error
	if err == nil {
		t.Errorf("Expected validation error for invalid status, got nil")
	}

	// Verify error is related to invalid status
	if err != ErrInvalidBillStatus {
		t.Errorf("Expected ErrInvalidBillStatus, got: %v", err)
	}
}

func TestService_Update_NotFound(t *testing.T) {
	service := setupTestService(t)
	ctx := context.Background()

	// Execute: Try to update non-existent bill
	updateParams := UpdateParams{
		Status: StatusClosed.String(),
	}

	_, err := service.Update(ctx, "550e8400-e29b-41d4-a716-446655440002", updateParams)

	// Assert: Should fail with not found error
	if err == nil {
		t.Errorf("Expected error for non-existent bill, got nil")
	}
}

func TestService_Delete(t *testing.T) {
	service := setupTestService(t)
	ctx := context.Background()

	// Setup: Create a bill first
	createParams := CreateParams{
		UserID:   "f47ac10b-58cc-4372-a567-0e02b2c3d481",
		Currency: "USD",
	}

	created, err := service.Create(ctx, createParams)
	if err != nil {
		t.Fatalf("Setup failed: %v", err)
	}

	// Execute: Delete the bill
	err = service.Delete(ctx, created.ID)

	// Assert
	if err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	// Verify the bill is actually deleted
	_, found, err := service.Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("Expected no error when getting deleted bill, got: %v", err)
	}

	if found {
		t.Errorf("Expected bill to not be found after deletion, got found=true")
	}
}

func TestService_Delete_NotFound(t *testing.T) {
	service := setupTestService(t)
	ctx := context.Background()

	// Execute: Try to delete non-existent bill
	err := service.Delete(ctx, "550e8400-e29b-41d4-a716-446655440002")

	// Assert: Delete should succeed even if bill doesn't exist (idempotent)
	if err != nil {
		t.Errorf("Expected no error for deleting non-existent bill, got: %v", err)
	}
}
