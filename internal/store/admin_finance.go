package store

import (
	"context"
	"time"

	"hexbit-back/internal/domain"
)

type AdminWallet struct {
	UserID      string    `json:"user_id"`
	Email       string    `json:"email"`
	DisplayName string    `json:"display_name"`
	Currency    string    `json:"currency"`
	Balance     float64   `json:"balance"`
	Version     uint64    `json:"version"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type AdminOrder struct {
	Order       domain.Order `json:"order"`
	UserID      string       `json:"user_id"`
	Email       string       `json:"email"`
	DisplayName string       `json:"display_name"`
}

type AdminRecharge struct {
	ID           string    `json:"id"`
	UserID       string    `json:"user_id"`
	Email        string    `json:"email"`
	DisplayName  string    `json:"display_name"`
	Kind         string    `json:"kind"`
	Amount       float64   `json:"amount"`
	BalanceAfter float64   `json:"balance_after"`
	Description  string    `json:"description"`
	CreatedAt    time.Time `json:"created_at"`
}

func (s *Store) AdminWallets(ctx context.Context, query string) ([]AdminWallet, error) {
	where := ""
	args := []any{}
	if query != "" {
		where = " WHERE u.email LIKE ? OR u.display_name LIKE ? OR u.public_id LIKE ?"
		like := "%" + query + "%"
		args = append(args, like, like, like)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT u.public_id,u.email,u.display_name,w.currency,w.balance,w.version,w.updated_at
		FROM wallets w JOIN users u ON u.id=w.user_id`+where+` ORDER BY w.updated_at DESC`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]AdminWallet, 0)
	for rows.Next() {
		var item AdminWallet
		if err := rows.Scan(&item.UserID, &item.Email, &item.DisplayName, &item.Currency, &item.Balance, &item.Version, &item.UpdatedAt); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (s *Store) AdminOrders(ctx context.Context, status, query string) ([]AdminOrder, error) {
	where := "1=1"
	args := []any{}
	if status != "" {
		where += " AND o.status=?"
		args = append(args, status)
	}
	if query != "" {
		where += " AND (o.public_id LIKE ? OR oi.resource_name LIKE ? OR off.name LIKE ? OR u.email LIKE ? OR u.display_name LIKE ?)"
		like := "%" + query + "%"
		args = append(args, like, like, like, like, like)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT u.public_id,u.email,u.display_name,o.id,o.public_id,o.order_type,o.status,
		CASE WHEN off.category='gpu' THEN 'GPU server' ELSE 'Compute instance' END,oi.resource_name,off.code,off.name,r.name,off.zone,oi.quantity,oi.billing_mode,oi.duration,oi.unit_price,
		o.original_amount,o.discount_amount,o.final_amount,o.currency,o.payment_method,o.created_at,o.paid_at,o.effective_at,o.finished_at
		FROM orders o JOIN users u ON u.id=o.user_id JOIN order_items oi ON oi.order_id=o.id JOIN offerings off ON off.id=oi.offering_id JOIN regions r ON r.id=off.region_id
		WHERE `+where+` ORDER BY o.created_at DESC`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]AdminOrder, 0)
	for rows.Next() {
		var item AdminOrder
		if err := rows.Scan(&item.UserID, &item.Email, &item.DisplayName, &item.Order.ID, &item.Order.PublicID, &item.Order.Type, &item.Order.Status, &item.Order.ResourceType, &item.Order.ResourceName, &item.Order.OfferingCode, &item.Order.OfferingName, &item.Order.Region, &item.Order.Zone, &item.Order.Quantity, &item.Order.BillingMode, &item.Order.Duration, &item.Order.UnitPrice, &item.Order.OriginalAmount, &item.Order.DiscountAmount, &item.Order.FinalAmount, &item.Order.Currency, &item.Order.PaymentMethod, &item.Order.CreatedAt, &item.Order.PaidAt, &item.Order.EffectiveAt, &item.Order.FinishedAt); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (s *Store) AdminRecharges(ctx context.Context, query string) ([]AdminRecharge, error) {
	where := "t.kind='topup'"
	args := []any{}
	if query != "" {
		where += " AND (t.public_id LIKE ? OR u.email LIKE ? OR u.display_name LIKE ? OR u.public_id LIKE ?)"
		like := "%" + query + "%"
		args = append(args, like, like, like, like)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT t.public_id,u.public_id,u.email,u.display_name,t.kind,t.amount,t.balance_after,t.description,t.created_at
		FROM wallet_transactions t JOIN wallets w ON w.id=t.wallet_id JOIN users u ON u.id=w.user_id WHERE `+where+` ORDER BY t.created_at DESC`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]AdminRecharge, 0)
	for rows.Next() {
		var item AdminRecharge
		if err := rows.Scan(&item.ID, &item.UserID, &item.Email, &item.DisplayName, &item.Kind, &item.Amount, &item.BalanceAfter, &item.Description, &item.CreatedAt); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}
