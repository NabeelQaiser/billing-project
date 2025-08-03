package billitem

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"encore.dev/storage/sqldb"
)

type pgRepository struct {
	db *sqldb.Database
}

func newPGRepository(db *sqldb.Database) *pgRepository {
	return &pgRepository{
		db: db,
	}
}

func (r *pgRepository) Create(ctx context.Context, params BillItem) (res BillItem, err error) {
	query := `
		INSERT INTO bill_items (bill_id, amount, currency, recorded_at, format, data)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, bill_id, amount, currency, recorded_at, format, data
	`

	row := r.db.QueryRow(ctx, query, params.BillID, params.Amount, params.Currency, params.RecordedAt, params.Format, params.Data)

	err = row.Scan(&res.ID, &res.BillID, &res.Amount, &res.Currency, &res.RecordedAt, &res.Format, &res.Data)
	if err != nil {
		return res, fmt.Errorf("failed to create bill item: %w", err)
	}

	return res, nil
}

func (r *pgRepository) Update(ctx context.Context, id string, params RepositoryUpdateParams) (res BillItem, err error) {
	// Build the SET clause dynamically
	var setParts []string
	var args []interface{}
	argIndex := 1

	if params.Amount != nil {
		setParts = append(setParts, fmt.Sprintf("amount = $%d", argIndex))
		args = append(args, *params.Amount)
		argIndex++
	}

	if params.Currency != nil {
		setParts = append(setParts, fmt.Sprintf("currency = $%d", argIndex))
		args = append(args, *params.Currency)
		argIndex++
	}

	if params.Data != nil {
		setParts = append(setParts, fmt.Sprintf("data = $%d", argIndex))
		args = append(args, params.Data)
		argIndex++
	}

	if len(setParts) == 0 {
		billItem, found, err := r.Get(ctx, id)
		if err != nil {
			return res, err
		}
		if !found {
			return res, fmt.Errorf("bill item with id %s not found", id)
		}
		return billItem, nil // No updates, just return the current bill item
	}

	// Add ID as the last argument for WHERE clause
	args = append(args, id)

	query := fmt.Sprintf(`
		UPDATE bill_items
		SET %s
		WHERE id = $%d
		RETURNING id, bill_id, amount, currency, recorded_at, format, data
	`, strings.Join(setParts, ", "), argIndex)

	row := r.db.QueryRow(ctx, query, args...)

	err = row.Scan(&res.ID, &res.BillID, &res.Amount, &res.Currency, &res.RecordedAt, &res.Format, &res.Data)
	if err != nil {
		return res, fmt.Errorf("failed to update bill item: %w", err)
	}

	return res, nil
}

func (r *pgRepository) Get(ctx context.Context, id string) (res BillItem, ok bool, err error) {
	query := `
		SELECT id, bill_id, amount, currency, recorded_at, format, data
		FROM bill_items
		WHERE id = $1
	`

	row := r.db.QueryRow(ctx, query, id)

	err = row.Scan(&res.ID, &res.BillID, &res.Amount, &res.Currency, &res.RecordedAt, &res.Format, &res.Data)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return res, false, nil
		}
		return res, false, fmt.Errorf("failed to get bill item: %w", err)
	}

	return res, true, nil
}

func (r *pgRepository) Search(ctx context.Context, params SearchParams) (res []BillItem, total int, err error) {
	// Build the WHERE clause dynamically
	var conditions []string
	var args []interface{}
	argIndex := 1

	if params.BillID != "" {
		conditions = append(conditions, fmt.Sprintf("bill_id = $%d", argIndex))
		args = append(args, params.BillID)
		argIndex++
	}

	if params.Format != "" {
		conditions = append(conditions, fmt.Sprintf("format = $%d", argIndex))
		args = append(args, params.Format)
		argIndex++
	}

	if params.Currency != "" {
		conditions = append(conditions, fmt.Sprintf("currency = $%d", argIndex))
		args = append(args, params.Currency)
		argIndex++
	}

	if params.AmountGreaterThan != nil {
		conditions = append(conditions, fmt.Sprintf("amount > $%d", argIndex))
		args = append(args, *params.AmountGreaterThan)
		argIndex++
	}

	if params.AmountLessThan != nil {
		conditions = append(conditions, fmt.Sprintf("amount < $%d", argIndex))
		args = append(args, *params.AmountLessThan)
		argIndex++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Get total count
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM bill_items %s", whereClause)
	row := r.db.QueryRow(ctx, countQuery, args...)
	if err = row.Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("failed to get total count: %w", err)
	}

	// Get the actual results
	dataQuery := fmt.Sprintf(`
		SELECT id, bill_id, amount, currency, recorded_at, format, data
		FROM bill_items
		%s
		ORDER BY recorded_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIndex, argIndex+1)

	args = append(args, params.Limit, params.Offset)

	rows, err := r.db.Query(ctx, dataQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query bill items: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var billItem BillItem
		err = rows.Scan(&billItem.ID, &billItem.BillID, &billItem.Amount, &billItem.Currency, &billItem.RecordedAt, &billItem.Format, &billItem.Data)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan bill item: %w", err)
		}
		res = append(res, billItem)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error iterating rows: %w", err)
	}

	return res, total, nil
}

func (r *pgRepository) Delete(ctx context.Context, id string) (err error) {
	query := `DELETE FROM bill_items WHERE id = $1`

	_, err = r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete bill item: %w", err)
	}

	return nil
}
