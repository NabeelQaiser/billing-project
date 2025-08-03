package temporal

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"encore.app/billing/bill"
	billitem "encore.app/billing/bill-item"
	"encore.app/pdf"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
	"go.temporal.io/sdk/workflow"
)

// Signal names
const (
	BillItemWriteSignal = "BILL-ITEM-WRITE"
	BillClosedSignal    = "BILL-CLOSED"
)

// BillingJourney represents the billing workflow struct with dependencies
type BillingJourney struct {
	temporalClient  client.Client
	billService     bill.Service
	billItemService billitem.Service
	taskQueue       string
	worker          worker.Worker
}

// NewBillingJourney creates a new BillingJourney instance
func NewBillingJourney(billService bill.Service, billItemService billitem.Service) *BillingJourney {
	temporalClient := GetTemporalClient()
	taskQueue := "billing-task-queue"

	// Create worker
	w := worker.New(temporalClient, taskQueue, worker.Options{})

	bj := &BillingJourney{
		temporalClient:  temporalClient,
		billService:     billService,
		billItemService: billItemService,
		taskQueue:       taskQueue,
		worker:          w,
	}

	// Register workflow and activities
	bj.registerWorkflowAndActivities()

	return bj
}

// registerWorkflowAndActivities registers the workflow and activities with the worker
func (bj *BillingJourney) registerWorkflowAndActivities() {
	// Register workflow
	bj.worker.RegisterWorkflow(bj.BillingJourneyWorkflow)

	// Register activities
	bj.worker.RegisterActivity(bj.UpdateBillTotal)
	bj.worker.RegisterActivity(bj.GenerateBillInvoice)
}

// StartWorker starts the worker to listen for tasks
func (bj *BillingJourney) StartWorker() error {
	return bj.worker.Start()
}

// StopWorker stops the worker
func (bj *BillingJourney) StopWorker() {
	bj.worker.Stop()
}

// StartWorkflow starts a new billing journey workflow
func (bj *BillingJourney) StartWorkflow(ctx context.Context, billID string) error {
	options := client.StartWorkflowOptions{
		ID:        billID, // Use bill ID as workflow ID
		TaskQueue: bj.taskQueue,
	}

	_, err := bj.temporalClient.ExecuteWorkflow(ctx, options, bj.BillingJourneyWorkflow, billID)
	return err
}

// SignalBillItemWrite sends a BILL-ITEM-WRITE signal to the workflow
func (bj *BillingJourney) SignalBillItemWrite(ctx context.Context, billID string) error {
	return bj.temporalClient.SignalWorkflow(ctx, billID, "", BillItemWriteSignal, nil)
}

// SignalBillClosed sends a BILL-CLOSED signal to the workflow
func (bj *BillingJourney) SignalBillClosed(ctx context.Context, billID string) error {
	return bj.temporalClient.SignalWorkflow(ctx, billID, "", BillClosedSignal, nil)
}

// BillingJourneyWorkflow defines the main workflow logic
func (bj *BillingJourney) BillingJourneyWorkflow(ctx workflow.Context, billID string) error {
	logger := workflow.GetLogger(ctx)
	logger.Info("Starting billing journey workflow", "billID", billID)

	// Set up signal channels
	billItemWriteChannel := workflow.GetSignalChannel(ctx, BillItemWriteSignal)
	billClosedChannel := workflow.GetSignalChannel(ctx, BillClosedSignal)

	hasBillClosed := false

	// Keep the workflow running until bill is closed
	for {
		if hasBillClosed {
			logger.Info("Bill has been closed, ending workflow", "billID", billID)

			break
		}
		selector := workflow.NewSelector(ctx)

		// Handle BILL-ITEM-WRITE signal
		selector.AddReceive(billItemWriteChannel, func(c workflow.ReceiveChannel, more bool) {
			if more {
				var signal interface{}
				c.Receive(ctx, &signal)
				logger.Info("Received BILL-ITEM-WRITE signal", "billID", billID)

				// Execute UpdateBillTotal activity
				activityOptions := workflow.ActivityOptions{
					StartToCloseTimeout: time.Minute * 5,
				}
				activityCtx := workflow.WithActivityOptions(ctx, activityOptions)

				err := workflow.ExecuteActivity(activityCtx, bj.UpdateBillTotal, billID).Get(ctx, nil)
				if err != nil {
					logger.Error("Failed to execute UpdateBillTotal activity", "error", err)
				} else {
					logger.Info("Successfully executed UpdateBillTotal activity", "billID", billID)
				}
			}
		})

		// Handle BILL-CLOSED signal
		selector.AddReceive(billClosedChannel, func(c workflow.ReceiveChannel, more bool) {
			if more {
				var signal interface{}
				c.Receive(ctx, &signal)
				logger.Info("Received BILL-CLOSED signal", "billID", billID)

				// Execute GenerateBillInvoice activity
				activityOptions := workflow.ActivityOptions{
					StartToCloseTimeout: time.Minute * 10,
				}
				activityCtx := workflow.WithActivityOptions(ctx, activityOptions)

				err := workflow.ExecuteActivity(activityCtx, bj.GenerateBillInvoice, billID).Get(ctx, nil)
				if err != nil {
					logger.Error("Failed to execute GenerateBillInvoice activity", "error", err)
				}

				logger.Info("Successfully executed GenerateBillInvoice activity, ending workflow", "billID", billID)
				hasBillClosed = true
			}
		})

		selector.Select(ctx)
	}

	return nil
}

// UpdateBillTotal activity updates the bill's total amount based on all bill items
func (bj *BillingJourney) UpdateBillTotal(ctx context.Context, billID string) error {
	// Get all bill items for this bill
	billItems, _, err := bj.billItemService.Search(ctx, billitem.SearchParams{
		BillID: billID,
		PageParams: billitem.PageParams{
			Limit:  1000, // Get all items - in production, consider pagination
			Offset: 0,
		},
	})
	if err != nil {
		return fmt.Errorf("failed to get bill items: %w", err)
	}

	// Calculate total amount
	var total float64
	for _, item := range billItems {
		total += item.Amount
	}

	// Update the bill with the new total
	_, err = bj.billService.Update(ctx, billID, bill.UpdateParams{
		Total: &total,
	})
	if err != nil {
		return fmt.Errorf("failed to update bill total: %w", err)
	}

	return nil
}

// GenerateBillInvoice activity generates a PDF invoice for the bill
func (bj *BillingJourney) GenerateBillInvoice(ctx context.Context, billID string) error {
	// Get the bill
	currentBill, exists, err := bj.billService.Get(ctx, billID)
	if err != nil {
		return fmt.Errorf("failed to get bill: %w", err)
	}
	if !exists {
		return fmt.Errorf("bill not found: %s", billID)
	}

	// Get all bill items for this bill
	billItems, _, err := bj.billItemService.Search(ctx, billitem.SearchParams{
		BillID: billID,
		PageParams: billitem.PageParams{
			Limit:  1000, // Get all items
			Offset: 0,
		},
	})
	if err != nil {
		return fmt.Errorf("failed to get bill items: %w", err)
	}

	// Generate invoice content
	var contentBuilder strings.Builder
	contentBuilder.WriteString(fmt.Sprintf("INVOICE - Bill ID: %s\n", billID))
	contentBuilder.WriteString(fmt.Sprintf("User ID: %s\n", currentBill.UserID))
	contentBuilder.WriteString(fmt.Sprintf("Status: %s\n", currentBill.Status))
	if currentBill.Total != nil {
		contentBuilder.WriteString(fmt.Sprintf("Total: %.2f %s\n", *currentBill.Total, currentBill.Currency))
	}
	contentBuilder.WriteString(fmt.Sprintf("Opened At: %s\n", currentBill.OpenedAt.Format(time.RFC3339)))
	if currentBill.ClosedAt != nil {
		contentBuilder.WriteString(fmt.Sprintf("Closed At: %s\n", currentBill.ClosedAt.Format(time.RFC3339)))
	}
	contentBuilder.WriteString("\n--- BILL ITEMS ---\n")

	// Add each bill item
	for _, item := range billItems {
		// Parse the item data to get the billable item
		var billableItem interface{}
		if item.Data != nil {
			switch item.Format {
			case billitem.FormatBasic.String():
				var basicItem billitem.BasicBillItem
				if err := json.Unmarshal(item.Data, &basicItem); err == nil {
					billableItem = &basicItem
				}
			default:
				// Handle other formats as needed
				billableItem = fmt.Sprintf("Item ID: %s, Amount: %.2f %s, Format: %s",
					item.ID, item.Amount, item.Currency, item.Format)
			}
		}

		// Add item string representation
		if stringer, ok := billableItem.(fmt.Stringer); ok {
			contentBuilder.WriteString(stringer.String())
		} else {
			contentBuilder.WriteString(fmt.Sprintf("Item ID: %s, Amount: %.2f %s\n",
				item.ID, item.Amount, item.Currency))
		}
	}

	// Generate PDF using the PDF service
	pdfResponse, err := pdf.RenderPDF(ctx, pdf.RenderPDFRequest{
		Content:  contentBuilder.String(),
		Filename: fmt.Sprintf("invoice_%s.pdf", billID),
	})
	if err != nil {
		return fmt.Errorf("failed to generate PDF: %w", err)
	}

	// Update bill metadata with the PDF URL
	metaData := bill.Meta{
		InvoiceURL: pdfResponse.URL,
	}

	_, err = bj.billService.Update(ctx, billID, bill.UpdateParams{
		Meta: metaData,
	})
	if err != nil {
		return fmt.Errorf("failed to update bill metadata: %w", err)
	}

	return nil
}
