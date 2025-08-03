package billitem

import (
	"context"
	"testing"

	"encore.app/billing/bill"
	"encore.dev/et"
)

func setupTestService(t *testing.T) (Service, bill.Service) {
	// Set up test database
	ctx := context.Background()
	testDB, err := et.NewTestDatabase(ctx, "billing")
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}

	// Get repository instance using the provider
	repo := GetRepository(testDB)

	// Get bill service instance using the provider
	billRepo := bill.GetRepository(testDB)
	billService := bill.GetService(billRepo)

	// Get service instance using the provider
	service := GetServiceInstance(repo, billService)

	return service, billService
}

func createTestBillItem(t *testing.T, service Service, billID string) BillItem {
	ctx := context.Background()
	basicItem := &BasicBillItem{
		SKU:       "TEST-001",
		Name:      "Test Item",
		Quantity:  2.0,
		UnitPrice: 50.0,
		Discount:  10.0,
		Currency:  "USD",
	}

	createParams := CreateParams{
		BillID:   billID,
		BillItem: basicItem,
	}

	created, err := service.Create(ctx, createParams)
	if err != nil {
		t.Fatalf("Failed to create test bill item: %v", err)
	}

	return created
}

func TestService_Create(t *testing.T) {
	service, billService := setupTestService(t)
	ctx := context.Background()

	// Setup: Create a test bill first
	testBill := createTestBill(t, billService, "550e8400-e29b-41d4-a716-446655440000")

	// Test data
	basicItem := &BasicBillItem{
		SKU:       "TEST-001",
		Name:      "Test Item",
		Quantity:  2.0,
		UnitPrice: 50.0,
		Discount:  10.0,
		Currency:  "USD",
	}

	createParams := CreateParams{
		BillID:   testBill.ID,
		BillItem: basicItem,
	}

	// Execute
	result, err := service.Create(ctx, createParams)

	// Assert
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if result.ID == "" {
		t.Error("Expected ID to be set")
	}

	if result.BillID != testBill.ID {
		t.Errorf("Expected BillID to be %s, got %s", testBill.ID, result.BillID)
	}

	if result.Amount != 90.0 { // (50 * 2) - (10% of 100) = 90
		t.Errorf("Expected Amount to be 90.0, got %f", result.Amount)
	}

	if result.Currency != "USD" {
		t.Errorf("Expected Currency to be USD, got %s", result.Currency)
	}

	if result.Format != FormatBasic.String() {
		t.Errorf("Expected Format to be %s, got %s", FormatBasic.String(), result.Format)
	}
}

func TestService_Create_ValidationError(t *testing.T) {
	service, billService := setupTestService(t)
	ctx := context.Background()

	// Setup: Create a test bill first
	testBill := createTestBill(t, billService, "550e8400-e29b-41d4-a716-446655440000")

	// Test data with invalid BillItem (missing SKU)
	basicItem := &BasicBillItem{
		SKU:       "", // Invalid - empty SKU
		Name:      "Test Item",
		Quantity:  2.0,
		UnitPrice: 50.0,
		Discount:  10.0,
		Currency:  "USD",
	}

	createParams := CreateParams{
		BillID:   testBill.ID,
		BillItem: basicItem,
	}

	// Execute
	_, err := service.Create(ctx, createParams)

	// Assert - should fail validation
	if err == nil {
		t.Error("Expected validation error, got nil")
	}
}

func TestService_Create_InvalidCurrency(t *testing.T) {
	service, billService := setupTestService(t)
	ctx := context.Background()

	// Setup: Create a test bill first
	testBill := createTestBill(t, billService, "550e8400-e29b-41d4-a716-446655440000")

	// Test data with invalid discount (> 100%)
	basicItem := &BasicBillItem{
		SKU:       "TEST-001",
		Name:      "Test Item",
		Quantity:  2.0,
		UnitPrice: 50.0,
		Discount:  50.0,
		Currency:  "USDT", // Invalid currency
	}

	createParams := CreateParams{
		BillID:   testBill.ID,
		BillItem: basicItem,
	}

	// Execute
	_, err := service.Create(ctx, createParams)

	// Assert - should fail validation
	if err == nil {
		t.Error("Expected validation error for invalid discount, got nil")
	}
}

func TestService_Get(t *testing.T) {
	service, billService := setupTestService(t)
	ctx := context.Background()

	// Setup: Create a test bill and bill item
	testBill := createTestBill(t, billService, "6ba7b810-9dad-11d1-80b4-00c04fd430c8")
	created := createTestBillItem(t, service, testBill.ID)

	// Execute
	result, found, err := service.Get(ctx, created.ID)

	// Assert
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if !found {
		t.Error("Expected bill item to be found")
	}

	if result.ID != created.ID {
		t.Errorf("Expected ID to be %s, got %s", created.ID, result.ID)
	}

	if result.BillID != testBill.ID {
		t.Errorf("Expected BillID to be %s, got %s", testBill.ID, result.BillID)
	}
}

func TestService_Get_NotFound(t *testing.T) {
	service, _ := setupTestService(t)
	ctx := context.Background()

	// Execute
	_, found, err := service.Get(ctx, "550e8400-e29b-41d4-a716-446655440001")

	// Assert
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if found {
		t.Error("Expected bill item not to be found")
	}
}

func TestService_Get_InvalidID(t *testing.T) {
	service, _ := setupTestService(t)
	ctx := context.Background()

	// Execute
	_, _, err := service.Get(ctx, "")

	// Assert
	if err == nil {
		t.Error("Expected error for empty ID, got nil")
	}
}

func TestService_Update(t *testing.T) {
	service, billService := setupTestService(t)
	ctx := context.Background()

	// Setup: Create a test bill and bill item
	testBill := createTestBill(t, billService, "f47ac10b-58cc-4372-a567-0e02b2c3d480")
	created := createTestBillItem(t, service, testBill.ID)

	// Execute: Update the bill item
	updateData := &BasicBillItem{
		SKU:       "TEST-002",
		Name:      "Updated Test Item",
		Quantity:  3.0,
		UnitPrice: 75.0,
		Discount:  15.0,
		Currency:  "USD",
	}

	updateParams := ServiceUpdateParams{
		Data: updateData,
	}

	result, err := service.Update(ctx, created.ID, updateParams)

	// Assert
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if result.ID != created.ID {
		t.Errorf("Expected ID to be %s, got %s", created.ID, result.ID)
	}

	expectedAmount := 75.0 * 3.0 * (1.0 - 15.0/100.0) // 191.25
	if result.Amount != expectedAmount {
		t.Errorf("Expected Amount to be %f, got %f", expectedAmount, result.Amount)
	}

	if result.Currency != "USD" {
		t.Errorf("Expected Currency to be USD, got %s", result.Currency)
	}

	// Verify the data was updated
	var updatedData BasicBillItem
	err = result.ParseData(&updatedData)
	if err != nil {
		t.Fatalf("Failed to parse updated data: %v", err)
	}

	if updatedData.SKU != "TEST-002" {
		t.Errorf("Expected SKU to be TEST-002, got %s", updatedData.SKU)
	}

	if updatedData.Name != "Updated Test Item" {
		t.Errorf("Expected Name to be 'Updated Test Item', got %s", updatedData.Name)
	}
}

func TestService_Update_NotFound(t *testing.T) {
	service, _ := setupTestService(t)
	ctx := context.Background()

	// Execute: Try to update non-existent bill item
	updateData := &BasicBillItem{
		SKU:       "TEST-002",
		Name:      "Updated Test Item",
		Quantity:  3.0,
		UnitPrice: 75.0,
		Discount:  15.0,
		Currency:  "USD",
	}

	updateParams := ServiceUpdateParams{
		Data: updateData,
	}

	_, err := service.Update(ctx, "550e8400-e29b-41d4-a716-446655440001", updateParams)

	// Assert: Should fail with not found error
	if err == nil {
		t.Error("Expected error for non-existent bill item, got nil")
	}
}

func TestService_Update_ClosedBill(t *testing.T) {
	service, billService := setupTestService(t)
	ctx := context.Background()

	// Setup: Create a test bill and bill item
	testBill := createTestBill(t, billService, "f47ac10b-58cc-4372-a567-0e02b2c3d480")
	created := createTestBillItem(t, service, testBill.ID)

	// Close the bill
	closedStatus := bill.StatusClosed.String()
	_, err := billService.Update(ctx, testBill.ID, bill.UpdateParams{
		Status: closedStatus,
	})
	if err != nil {
		t.Fatalf("Failed to close bill: %v", err)
	}

	// Execute: Try to update bill item on closed bill
	updateData := &BasicBillItem{
		SKU:       "TEST-002",
		Name:      "Updated Test Item",
		Quantity:  3.0,
		UnitPrice: 75.0,
		Discount:  15.0,
		Currency:  "USD",
	}

	updateParams := ServiceUpdateParams{
		Data: updateData,
	}

	_, err = service.Update(ctx, created.ID, updateParams)

	// Assert: Should fail because bill is not mutable
	if err == nil {
		t.Error("Expected error for updating item on closed bill, got nil")
	}
}

func TestService_Update_ValidationError(t *testing.T) {
	service, billService := setupTestService(t)
	ctx := context.Background()

	// Setup: Create a test bill and bill item
	testBill := createTestBill(t, billService, "f47ac10b-58cc-4372-a567-0e02b2c3d480")
	created := createTestBillItem(t, service, testBill.ID)

	// Execute: Update with invalid data
	updateData := &BasicBillItem{
		Discount: 150.0, // Invalid - discount > 100%
	}

	updateParams := ServiceUpdateParams{
		Data: updateData,
	}

	_, err := service.Update(ctx, created.ID, updateParams)

	// Assert: Should fail validation
	if err == nil {
		t.Error("Expected validation error, got nil")
	}
}

func TestService_Search(t *testing.T) {
	service, billService := setupTestService(t)
	ctx := context.Background()

	// Setup: Create test bills and bill items
	testBill1 := createTestBill(t, billService, "f47ac10b-58cc-4372-a567-0e02b2c3d479")
	testBill2 := createTestBill(t, billService, "6ba7b811-9dad-11d1-80b4-00c04fd430c8")

	// Create multiple bill items
	createTestBillItem(t, service, testBill1.ID)
	createTestBillItem(t, service, testBill1.ID)
	createTestBillItem(t, service, testBill2.ID)

	// Test 1: Search by BillID
	searchParams := SearchParams{
		PageParams: PageParams{Limit: 10, Offset: 0},
		BillID:     testBill1.ID,
	}

	results, total, err := service.Search(ctx, searchParams)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if total != 2 {
		t.Errorf("Expected total to be 2, got %d", total)
	}

	if len(results) != 2 {
		t.Errorf("Expected 2 results, got %d", len(results))
	}

	// Verify all results belong to testBill1
	for _, result := range results {
		if result.BillID != testBill1.ID {
			t.Errorf("Expected BillID to be %s, got %s", testBill1.ID, result.BillID)
		}
	}

	// Test 2: Search with pagination
	searchParams = SearchParams{
		PageParams: PageParams{Limit: 1, Offset: 0},
	}

	results, total, err = service.Search(ctx, searchParams)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if total != 3 {
		t.Errorf("Expected total to be 3, got %d", total)
	}

	if len(results) != 1 {
		t.Errorf("Expected 1 result, got %d", len(results))
	}

	// Test 3: Search with offset
	searchParams = SearchParams{
		PageParams: PageParams{Limit: 10, Offset: 1},
	}

	results, total, err = service.Search(ctx, searchParams)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if total != 3 {
		t.Errorf("Expected total to be 3, got %d", total)
	}

	if len(results) != 2 {
		t.Errorf("Expected 2 results, got %d", len(results))
	}
}

func TestService_Search_ByCurrency(t *testing.T) {
	service, billService := setupTestService(t)
	ctx := context.Background()

	// Setup: Create test bill
	testBill := createTestBill(t, billService, "f47ac10b-58cc-4372-a567-0e02b2c3d479")

	// Create bill items with different currencies
	basicItemUSD := &BasicBillItem{
		SKU:       "TEST-001",
		Name:      "Test Item USD",
		Quantity:  1.0,
		UnitPrice: 50.0,
		Discount:  0.0,
		Currency:  "USD",
	}

	basicItemGEL := &BasicBillItem{
		SKU:       "TEST-002",
		Name:      "Test Item GEL",
		Quantity:  1.0,
		UnitPrice: 45.0,
		Discount:  0.0,
		Currency:  "USD",
	}

	_, err := service.Create(ctx, CreateParams{BillID: testBill.ID, BillItem: basicItemUSD})
	if err != nil {
		t.Fatalf("Failed to create USD item: %v", err)
	}

	_, err = service.Create(ctx, CreateParams{BillID: testBill.ID, BillItem: basicItemGEL})
	if err != nil {
		t.Fatalf("Failed to create USD item: %v", err)
	}

	// Search by currency
	searchParams := SearchParams{
		PageParams: PageParams{Limit: 10, Offset: 0},
		Currency:   "USD",
	}

	results, total, err := service.Search(ctx, searchParams)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if total != 2 {
		t.Errorf("Expected total to be 2, got %d", total)
	}

	if len(results) != 2 {
		t.Errorf("Expected 2 results, got %d", len(results))
	}

	if results[0].Currency != "USD" {
		t.Errorf("Expected currency to be USD, got %s", results[0].Currency)
	}
}

func TestService_Delete(t *testing.T) {
	service, billService := setupTestService(t)
	ctx := context.Background()

	// Setup: Create a test bill and bill item
	testBill := createTestBill(t, billService, "f47ac10b-58cc-4372-a567-0e02b2c3d480")
	created := createTestBillItem(t, service, testBill.ID)

	// Execute: Delete the bill item
	err := service.Delete(ctx, created.ID)

	// Assert
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	// Verify the bill item is actually deleted
	_, found, err := service.Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("Expected no error when checking deleted item, got: %v", err)
	}

	if found {
		t.Error("Expected bill item to be deleted, but it was found")
	}
}

func TestService_Delete_NotFound(t *testing.T) {
	service, _ := setupTestService(t)
	ctx := context.Background()

	// Execute: Try to delete non-existent bill item
	err := service.Delete(ctx, "550e8400-e29b-41d4-a716-446655440001")

	// Assert: Delete should return error if bill item doesn't exist (idempotent)
	if err == nil {
		t.Fatalf("Expected error for deleting non-existent item, got: %v", err)
	}
}

func TestService_Delete_InvalidID(t *testing.T) {
	service, _ := setupTestService(t)
	ctx := context.Background()

	// Execute
	err := service.Delete(ctx, "")

	// Assert
	if err == nil {
		t.Error("Expected error for empty ID, got nil")
	}

	if err != ErrInvalidID {
		t.Errorf("Expected ErrInvalidID, got %v", err)
	}
}

func TestService_Update_PartialInput(t *testing.T) {
	service, billService := setupTestService(t)
	ctx := context.Background()

	// Setup: Create a test bill and bill item with initial data
	testBill := createTestBill(t, billService, "f47ac10b-58cc-4372-a567-0e02b2c3d480")

	// Create initial bill item with complete data
	initialItem := &BasicBillItem{
		SKU:       "INITIAL-001",
		Name:      "Initial Test Item",
		Quantity:  2.0,
		UnitPrice: 50.0,
		Discount:  10.0,
		Currency:  "USD",
	}

	createParams := CreateParams{
		BillID:   testBill.ID,
		BillItem: initialItem,
	}

	created, err := service.Create(ctx, createParams)
	if err != nil {
		t.Fatalf("Failed to create initial bill item: %v", err)
	}

	// Verify initial state
	if created.Amount != 90.0 { // (50 * 2) - (10% of 100) = 90
		t.Errorf("Expected initial Amount to be 90.0, got %f", created.Amount)
	}

	// Execute: Update with partial data - only change UnitPrice and Quantity
	partialUpdateData := &BasicBillItem{
		UnitPrice: 60.0, // Only updating price
		Quantity:  3.0,  // Only updating quantity
		// SKU, Name, Discount, Currency are not provided - should be preserved
	}

	updateParams := ServiceUpdateParams{
		Data: partialUpdateData,
	}

	result, err := service.Update(ctx, created.ID, updateParams)

	// Assert
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if result.ID != created.ID {
		t.Errorf("Expected ID to be %s, got %s", created.ID, result.ID)
	}

	// Calculate expected amount: (60 * 3) - (10% of 180) = 180 - 18 = 162
	expectedAmount := 60.0 * 3.0 * (1.0 - 10.0/100.0) // 162.0
	if result.Amount != expectedAmount {
		t.Errorf("Expected Amount to be %f, got %f", expectedAmount, result.Amount)
	}

	if result.Currency != "USD" {
		t.Errorf("Expected Currency to be USD, got %s", result.Currency)
	}

	// Verify the merged data - existing fields should be preserved, new fields updated
	var updatedData BasicBillItem
	err = result.ParseData(&updatedData)
	if err != nil {
		t.Fatalf("Failed to parse updated data: %v", err)
	}

	// Check that partial fields were updated
	if updatedData.UnitPrice != 60.0 {
		t.Errorf("Expected UnitPrice to be 60.0, got %f", updatedData.UnitPrice)
	}

	if updatedData.Quantity != 3.0 {
		t.Errorf("Expected Quantity to be 3.0, got %f", updatedData.Quantity)
	}

	// Check that non-provided fields were preserved from original
	if updatedData.SKU != "INITIAL-001" {
		t.Errorf("Expected SKU to be preserved as 'INITIAL-001', got %s", updatedData.SKU)
	}

	if updatedData.Name != "Initial Test Item" {
		t.Errorf("Expected Name to be preserved as 'Initial Test Item', got %s", updatedData.Name)
	}

	if updatedData.Discount != 10.0 {
		t.Errorf("Expected Discount to be preserved as 10.0, got %f", updatedData.Discount)
	}

	if updatedData.Currency != "USD" {
		t.Errorf("Expected Currency to be preserved as 'USD', got %s", updatedData.Currency)
	}

	// Test another partial update - only change discount
	partialUpdateData2 := &BasicBillItem{
		Discount: 20.0, // Only updating discount
		// All other fields should be preserved from the previous update
	}

	updateParams2 := ServiceUpdateParams{
		Data: partialUpdateData2,
	}

	result2, err := service.Update(ctx, created.ID, updateParams2)
	if err != nil {
		t.Fatalf("Expected no error on second update, got: %v", err)
	}

	// Calculate expected amount with new discount: (60 * 3) - (20% of 180) = 180 - 36 = 144
	expectedAmount2 := 60.0 * 3.0 * (1.0 - 20.0/100.0) // 144.0
	if result2.Amount != expectedAmount2 {
		t.Errorf("Expected Amount after second update to be %f, got %f", expectedAmount2, result2.Amount)
	}

	// Verify the data after second partial update
	var updatedData2 BasicBillItem
	err = result2.ParseData(&updatedData2)
	if err != nil {
		t.Fatalf("Failed to parse data after second update: %v", err)
	}

	// Check that discount was updated
	if updatedData2.Discount != 20.0 {
		t.Errorf("Expected Discount to be updated to 20.0, got %f", updatedData2.Discount)
	}

	// Check that all other fields from previous update were preserved
	if updatedData2.SKU != "INITIAL-001" {
		t.Errorf("Expected SKU to remain 'INITIAL-001', got %s", updatedData2.SKU)
	}

	if updatedData2.Name != "Initial Test Item" {
		t.Errorf("Expected Name to remain 'Initial Test Item', got %s", updatedData2.Name)
	}

	if updatedData2.UnitPrice != 60.0 {
		t.Errorf("Expected UnitPrice to remain 60.0, got %f", updatedData2.UnitPrice)
	}

	if updatedData2.Quantity != 3.0 {
		t.Errorf("Expected Quantity to remain 3.0, got %f", updatedData2.Quantity)
	}

	if updatedData2.Currency != "USD" {
		t.Errorf("Expected Currency to remain 'USD', got %s", updatedData2.Currency)
	}
}
