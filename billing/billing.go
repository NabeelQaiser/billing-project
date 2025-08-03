package billing

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"encore.app/billing/bill"
	billitem "encore.app/billing/bill-item"
	"encore.app/billing/db"
	"encore.app/billing/temporal"
	"encore.dev/beta/errs"
)

// Service represents the billing service with its dependencies
type Service struct {
	billService     bill.Service
	billItemService billitem.Service
	billingJourney  *temporal.BillingJourney
}

// Initialize the billing service with its dependencies
var billingService *Service

func init() {
	// Initialize repositories
	billRepo := bill.GetRepository(db.DbInstance)
	billItemRepo := billitem.GetRepository(db.DbInstance)

	// Initialize services
	billSvc := bill.GetService(billRepo)
	billItemSvc := billitem.GetServiceInstance(billItemRepo, billSvc)

	// Initialize temporal billing journey
	billingJourney := temporal.NewBillingJourney(billSvc, billItemSvc)

	// Start the temporal worker
	go func() {
		if err := billingJourney.StartWorker(); err != nil {
			// Log error but don't fail the service initialization
			fmt.Printf("Failed to start temporal worker: %v\n", err)
		}
	}()

	// Initialize billing service
	billingService = &Service{
		billService:     billSvc,
		billItemService: billItemSvc,
		billingJourney:  billingJourney,
	}
}

// Health check endpoint
//
//encore:api public
func Health(ctx context.Context) error {
	// This function is used to check the health of the billing service.
	// It can be used by load balancers or monitoring systems to ensure the service is running.
	return nil
}

// StartBillingRequest represents the request to start a new bill
type StartBillingRequest struct {
	UserID   string `json:"userId"`
	Currency string `json:"currency"`
}

// StartBillingResponse represents the response when starting a new bill
type StartBillingResponse struct {
	Bill bill.Bill `json:"bill"`
}

// StartBilling creates a new bill for a user
//
//encore:api public method=POST path=/billing/start
func StartBilling(ctx context.Context, req StartBillingRequest) (*StartBillingResponse, error) {
	// Create bill
	createdBill, err := billingService.billService.Create(ctx, bill.CreateParams{
		UserID:   req.UserID,
		Currency: req.Currency,
	})
	if err != nil {
		return nil, &errs.Error{
			Code:    errs.Internal,
			Message: fmt.Sprintf("failed to create bill: %v", err),
		}
	}

	// Start the billing journey workflow
	err = billingService.billingJourney.StartWorkflow(ctx, createdBill.ID)
	if err != nil {
		// Log the error but don't fail the API call
		fmt.Printf("Failed to start billing workflow for bill %s: %v\n", createdBill.ID, err)
	}

	return &StartBillingResponse{
		Bill: createdBill,
	}, nil
}

// AddBillItemRequest represents the request to add a bill item
//
// Available bill item formats:
//
// BASIC format expects the following data structure:
//
//	{
//	  "sku": "string",           // Required - Stock Keeping Unit identifier
//	  "name": "string",          // Optional - Display name of the item
//	  "quantity": 1.0,           // Optional - Quantity of items (default: 1.0)
//	  "unitPrice": 10.50,        // Required - Price per unit
//	  "discount": 5.0,           // Optional - Discount percentage (0-100, default: 0.0)
//	  "currency": "USD"          // Required - Three-letter currency code (e.g., USD, GEL, GBP)
//	}
//
// Example BASIC bill item:
//
//	{
//	  "billId": "bill-123",
//	  "format": "BASIC",
//	  "data": {
//	    "sku": "PROD-001",
//	    "name": "Premium Widget",
//	    "quantity": 2.0,
//	    "unitPrice": 25.99,
//	    "discount": 10.0,
//	    "currency": "USD"
//	  }
//	}
type AddBillItemRequest struct {
	BillID string          `json:"billId"`
	Format string          `json:"format"`
	Data   json.RawMessage `json:"data"`
}

// AddBillItemResponse represents the response when adding a bill item
type AddBillItemResponse struct {
	BillItem billitem.BillItem `json:"billItem"`
}

// AddBillItem adds a new item to an existing bill
//
//encore:api public method=POST path=/billing/items
func AddBillItem(ctx context.Context, req AddBillItemRequest) (*AddBillItemResponse, error) {
	billableItem, err := billitem.ResolveBillItemData(req.Format, req.Data)
	if err != nil {
		return nil, &errs.Error{
			Code:    errs.InvalidArgument,
			Message: fmt.Sprintf("failed to resolve bill item data: %v", err),
		}
	}

	// Create bill item
	createdBillItem, err := billingService.billItemService.Create(ctx, billitem.CreateParams{
		BillID:   req.BillID,
		BillItem: billableItem,
	})
	if err != nil {
		return nil, &errs.Error{
			Code:    errs.Internal,
			Message: fmt.Sprintf("failed to create bill item: %v", err),
		}
	}

	// Signal the workflow about bill item write
	err = billingService.billingJourney.SignalBillItemWrite(ctx, req.BillID)
	if err != nil {
		// Log the error but don't fail the API call
		fmt.Printf("Failed to signal bill item write for bill %s: %v\n", req.BillID, err)
	}

	return &AddBillItemResponse{
		BillItem: createdBillItem,
	}, nil
}

// UpdateBillItemRequest represents the request to update a bill item
//
// The data field can contain any of the supported bill item formats.
// Currently supported formats:
//
// BASIC format expects the following data structure (all fields are optional for updates):
//
//	{
//	  "sku": "string",           // Optional - Stock Keeping Unit identifier
//	  "name": "string",          // Optional - Display name of the item
//	  "quantity": 1.0,           // Optional - Quantity of items
//	  "unitPrice": 10.50,        // Optional - Price per unit
//	  "discount": 5.0,           // Optional - Discount percentage (0-100)
//	  "currency": "USD"          // Optional - Three-letter currency code (e.g., USD, GEL, GBP)
//	}
//
// Example BASIC bill item update request:
//
//	{
//	  "data": {
//	    "quantity": 3.0,
//	    "unitPrice": 29.99,
//	    "discount": 15.0
//	  }
//	}
//
// Note: Only the fields provided in the data object will be updated.
// The bill item's format cannot be changed after creation.
type UpdateBillItemRequest struct {
	Data json.RawMessage `json:"data"`
}

// UpdateBillItemResponse represents the response when updating a bill item
type UpdateBillItemResponse struct {
	BillItem billitem.BillItem `json:"billItem"`
}

// UpdateBillItem updates an existing bill item with new data
//
//encore:api public method=PUT path=/billing/items/:billItemId
func UpdateBillItem(ctx context.Context, billItemId string, req UpdateBillItemRequest) (*UpdateBillItemResponse, error) {
	// Update bill item
	updatedBillItem, err := billingService.billItemService.Update(ctx, billItemId, billitem.ServiceUpdateParams{
		Data: req.Data,
	})
	if err != nil {
		return nil, &errs.Error{
			Code:    errs.Internal,
			Message: fmt.Sprintf("failed to update bill item: %v", err),
		}
	}

	// Signal the workflow about bill item write
	err = billingService.billingJourney.SignalBillItemWrite(ctx, updatedBillItem.BillID)
	if err != nil {
		// Log the error but don't fail the API call
		fmt.Printf("Failed to signal bill item write for bill %s: %v\n", updatedBillItem.BillID, err)
	}

	return &UpdateBillItemResponse{
		BillItem: updatedBillItem,
	}, nil
}

// DeleteBillItemResponse represents the response when deleting a bill item
type DeleteBillItemResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// DeleteBillItem deletes an existing bill item by its ID
//
// This endpoint removes a bill item from the system. Once deleted, the bill item
// cannot be recovered. The bill's total will be recalculated.
//
// Path parameter:
//   - billItemId: The unique identifier of the bill item to delete
//
// Example request:
//
//	DELETE /billing/items/item-456
//
// Example response:
//
//	{
//	  "success": true,
//	  "message": "Bill item deleted successfully"
//	}
//
// Error responses:
//   - 500 Internal Server Error: Database or other internal error
//
//encore:api public method=DELETE path=/billing/items/:billItemId
func DeleteBillItem(ctx context.Context, billItemId string) (*DeleteBillItemResponse, error) {
	// Get the bill item first to know which bill it belongs to
	billItem, exists, err := billingService.billItemService.Get(ctx, billItemId)
	if err != nil {
		return nil, &errs.Error{
			Code:    errs.Internal,
			Message: fmt.Sprintf("failed to get bill item: %v", err),
		}
	}
	if !exists {
		return nil, &errs.Error{
			Code:    errs.NotFound,
			Message: "bill item not found",
		}
	}

	// Delete the bill item
	err = billingService.billItemService.Delete(ctx, billItemId)
	if err != nil {
		return nil, &errs.Error{
			Code:    errs.Internal,
			Message: fmt.Sprintf("failed to delete bill item: %v", err),
		}
	}

	// Signal the workflow about bill item write
	err = billingService.billingJourney.SignalBillItemWrite(ctx, billItem.BillID)
	if err != nil {
		// Log the error but don't fail the API call
		fmt.Printf("Failed to signal bill item write for bill %s: %v\n", billItem.BillID, err)
	}

	return &DeleteBillItemResponse{
		Success: true,
		Message: "Bill item deleted successfully",
	}, nil
}

// CloseBillRequest represents the request to close a bill
type CloseBillRequest struct {
	BillID string `json:"billId"`
}

// CloseBillResponse represents the response when closing a bill
type CloseBillResponse struct {
	Bill     bill.Bill           `json:"bill"`
	BilItems []billitem.BillItem `json:"billItems"`
}

// CloseBill closes an existing bill and returns the bill with its items
//
//encore:api public method=POST path=/billing/close
func CloseBill(ctx context.Context, req CloseBillRequest) (*CloseBillResponse, error) {
	// Get current bill to check if it exists and is mutable
	currentBill, exists, err := billingService.billService.Get(ctx, req.BillID)
	if err != nil {
		return nil, &errs.Error{
			Code:    errs.Internal,
			Message: fmt.Sprintf("failed to get bill: %v", err),
		}
	}
	if !exists {
		return nil, &errs.Error{
			Code:    errs.NotFound,
			Message: "bill not found",
		}
	}

	// Check if bill can be closed
	isMutable, err := currentBill.IsMutable()
	if err != nil {
		return nil, &errs.Error{
			Code:    errs.Internal,
			Message: fmt.Sprintf("failed to check bill mutability: %v", err),
		}
	}
	if !isMutable {
		return nil, &errs.Error{
			Code:    errs.InvalidArgument,
			Message: "bill is already closed",
		}
	}

	// Close the bill by updating its status and total
	closedTime := time.Now()
	updatedBill, err := billingService.billService.Update(ctx, req.BillID, bill.UpdateParams{
		Status:   bill.StatusClosed.String(),
		ClosedAt: &closedTime,
	})
	if err != nil {
		return nil, &errs.Error{
			Code:    errs.Internal,
			Message: fmt.Sprintf("failed to close bill: %v", err),
		}
	}
	// Get all bill items for this bill
	billItems, _, err := billingService.billItemService.Search(ctx, billitem.SearchParams{
		BillID: req.BillID,
		PageParams: billitem.PageParams{
			Limit:  1000, // Get all items - in production, consider pagination
			Offset: 0,
		},
	})
	if err != nil {
		return nil, &errs.Error{
			Code:    errs.Internal,
			Message: fmt.Sprintf("failed to get bill items: %v", err),
		}
	}

	// Signal the workflow about bill closure
	err = billingService.billingJourney.SignalBillClosed(ctx, req.BillID)
	if err != nil {
		// Log the error but don't fail the API call
		fmt.Printf("Failed to signal bill closed for bill %s: %v\n", req.BillID, err)
	}

	return &CloseBillResponse{
		Bill:     updatedBill,
		BilItems: billItems,
	}, nil
}

// GetBillByIDRequest represents the request to get a bill by ID
type GetBillByIDRequest struct {
	BillID string `json:"billId"`
}

// GetBillByIDResponse represents the response when getting a bill by ID
type GetBillByIDResponse struct {
	Bill      bill.Bill           `json:"bill"`
	BillItems []billitem.BillItem `json:"billItems"`
}

// GetBillByID retrieves a bill by its ID along with all associated bill items
//
//encore:api public method=GET path=/billing/bills/:billId
func GetBillByID(ctx context.Context, billId string) (*GetBillByIDResponse, error) {
	// Get the bill
	billRecord, exists, err := billingService.billService.Get(ctx, billId)
	if err != nil {
		return nil, &errs.Error{
			Code:    errs.Internal,
			Message: fmt.Sprintf("failed to get bill: %v", err),
		}
	}
	if !exists {
		return nil, &errs.Error{
			Code:    errs.NotFound,
			Message: "bill not found",
		}
	}

	// Get all bill items for this bill
	billItems, _, err := billingService.billItemService.Search(ctx, billitem.SearchParams{
		BillID: billId,
		PageParams: billitem.PageParams{
			Limit:  1000, // Get all items - in production, consider pagination
			Offset: 0,
		},
	})
	if err != nil {
		return nil, &errs.Error{
			Code:    errs.Internal,
			Message: fmt.Sprintf("failed to get bill items: %v", err),
		}
	}

	return &GetBillByIDResponse{
		Bill:      billRecord,
		BillItems: billItems,
	}, nil
}

// SearchRequest represents the search parameters for bills and bill items
// In this:
// - userId (optional): Filter bills by user ID
// - status (optional): Filter bills by status
// - limit (optional): Maximum number of bills to return (default: 50, max: 1000)
// - offset (optional): Offset for pagination (default: 0)
type SearchRequest struct {
	// Bill search parameters
	UserID string `query:"userId" json:"userId,omitempty"`
	Status string `query:"status" json:"status,omitempty"`

	// Pagination
	Limit  int `query:"limit" json:"limit,omitempty"`
	Offset int `query:"offset" json:"offset,omitempty"`
}

// SearchResponse represents the search results
type SearchResponse struct {
	Bills  []BillWithItems `json:"bills"`
	Total  int             `json:"total"`
	Limit  int             `json:"limit"`
	Offset int             `json:"offset"`
}

// BillWithItems represents a bill with its associated items
type BillWithItems struct {
	Bill      bill.Bill           `json:"bill"`
	BillItems []billitem.BillItem `json:"billItems"`
}

// Search searches for bills and their associated bill items
//
//encore:api public method=GET path=/billing/search
func Search(ctx context.Context, req SearchRequest) (*SearchResponse, error) {
	// Set default pagination
	if req.Limit <= 0 {
		req.Limit = 50
	}
	if req.Limit > 1000 {
		req.Limit = 1000
	}

	// Build bill search parameters
	searchParams := bill.SearchParams{
		PageParams: bill.PageParams{
			Limit:  req.Limit,
			Offset: req.Offset,
		},
		UserID: req.UserID,
		Status: req.Status,
	}

	// Search bills
	bills, totalCount, err := billingService.billService.Search(ctx, searchParams)
	if err != nil {
		return nil, &errs.Error{
			Code:    errs.Internal,
			Message: fmt.Sprintf("failed to search bills: %v", err),
		}
	}

	// For each bill, get its items
	billsWithItems := make([]BillWithItems, 0, len(bills))
	for _, b := range bills {
		billItems, _, err := billingService.billItemService.Search(ctx, billitem.SearchParams{
			BillID: b.ID,
			PageParams: billitem.PageParams{
				Limit:  1000, // Get all items for each bill
				Offset: 0,
			},
		})
		if err != nil {
			return nil, &errs.Error{
				Code:    errs.Internal,
				Message: fmt.Sprintf("failed to get bill items for bill %s: %v", b.ID, err),
			}
		}

		billsWithItems = append(billsWithItems, BillWithItems{
			Bill:      b,
			BillItems: billItems,
		})
	}

	return &SearchResponse{
		Bills:  billsWithItems,
		Total:  totalCount,
		Limit:  req.Limit,
		Offset: req.Offset,
	}, nil
}
