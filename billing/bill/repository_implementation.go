package bill

import (
	"context"
	"database/sql"
	"encoding/json"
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

func (r *pgRepository) Create(ctx context.Context, params Bill) (res Bill, err error) {
	query := `
		INSERT INTO bills (user_id, total, currency, status, meta, opened_at, closed_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, user_id, total, currency, status, meta, opened_at, closed_at
	`

	row := r.db.QueryRow(ctx, query, params.UserID, params.Total, params.Currency, params.Status, params.Meta, params.OpenedAt, params.ClosedAt)

	err = row.Scan(&res.ID, &res.UserID, &res.Total, &res.Currency, &res.Status, &res.Meta, &res.OpenedAt, &res.ClosedAt)
	if err != nil {
		return res, fmt.Errorf("failed to create bill: %w", err)
	}

	return res, nil
}

func (r *pgRepository) Get(ctx context.Context, id string) (res Bill, ok bool, err error) {
	query := `
		SELECT id, user_id, total, currency, status, meta, opened_at, closed_at
		FROM bills
		WHERE id = $1
	`

	row := r.db.QueryRow(ctx, query, id)

	err = row.Scan(&res.ID, &res.UserID, &res.Total, &res.Currency, &res.Status, &res.Meta, &res.OpenedAt, &res.ClosedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return res, false, nil
		}
		return res, false, fmt.Errorf("failed to get bill: %w", err)
	}

	return res, true, nil
}

func (r *pgRepository) Search(ctx context.Context, params SearchParams) (res []Bill, total int, err error) {
	// Build the WHERE clause dynamically
	var conditions []string
	var args []interface{}
	argIndex := 1

	if params.UserID != "" {
		conditions = append(conditions, fmt.Sprintf("user_id = $%d", argIndex))
		args = append(args, params.UserID)
		argIndex++
	}

	if params.Status != "" {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIndex))
		args = append(args, params.Status)
		argIndex++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Get total count
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM bills %s", whereClause)
	row := r.db.QueryRow(ctx, countQuery, args...)
	if err = row.Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("failed to get total count: %w", err)
	}

	// Get the actual results
	dataQuery := fmt.Sprintf(`
		SELECT id, user_id, total, currency, status, meta, opened_at, closed_at
		FROM bills
		%s
		ORDER BY opened_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIndex, argIndex+1)

	args = append(args, params.Limit, params.Offset)

	rows, err := r.db.Query(ctx, dataQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query bills: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var bill Bill
		err = rows.Scan(&bill.ID, &bill.UserID, &bill.Total, &bill.Currency, &bill.Status, &bill.Meta, &bill.OpenedAt, &bill.ClosedAt)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan bill: %w", err)
		}
		res = append(res, bill)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error iterating rows: %w", err)
	}

	return res, total, nil
}

func (r *pgRepository) Update(ctx context.Context, id string, params UpdateParams) (res Bill, err error) {
	// Build the SET clause dynamically
	var setParts []string
	var args []interface{}
	argIndex := 1

	if params.Total != nil {
		setParts = append(setParts, fmt.Sprintf("total = $%d", argIndex))
		args = append(args, *params.Total)
		argIndex++
	}

	if params.Status != "" {
		setParts = append(setParts, fmt.Sprintf("status = $%d", argIndex))
		args = append(args, params.Status)
		argIndex++
	}

	if params.Meta != nil {
		metaJSON, err := json.Marshal(params.Meta)
		if err != nil {
			return res, fmt.Errorf("failed to marshal meta: %w", err)
		}
		setParts = append(setParts, fmt.Sprintf("meta = $%d", argIndex))
		args = append(args, metaJSON)
		argIndex++
	}

	if params.ClosedAt != nil {
		setParts = append(setParts, fmt.Sprintf("closed_at = $%d", argIndex))
		args = append(args, *params.ClosedAt)
		argIndex++
	}

	if len(setParts) == 0 {
		bill, found, err := r.Get(ctx, id)
		if err != nil {
			return res, err
		}
		if !found {
			return res, fmt.Errorf("bill with id %s not found", id)
		}
		return bill, nil // No updates, just return the current bill
	}

	// Add ID as the last argument for WHERE clause
	args = append(args, id)

	query := fmt.Sprintf(`
		UPDATE bills
		SET %s
		WHERE id = $%d
		RETURNING id, user_id, total, currency, status, meta, opened_at, closed_at
	`, strings.Join(setParts, ", "), argIndex)

	row := r.db.QueryRow(ctx, query, args...)

	err = row.Scan(&res.ID, &res.UserID, &res.Total, &res.Currency, &res.Status, &res.Meta, &res.OpenedAt, &res.ClosedAt)
	if err != nil {
		return res, fmt.Errorf("failed to update bill: %w", err)
	}

	return res, nil
}

func (r *pgRepository) Delete(ctx context.Context, id string) (err error) {
	query := `DELETE FROM bills WHERE id = $1`

	_, err = r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete bill: %w", err)
	}

	return nil
}
