package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"

	"hexbit-back/internal/domain"
)

type Store struct {
	db *sql.DB
}

func New(db *sql.DB) *Store { return &Store{db: db} }

func (s *Store) Ping(ctx context.Context) error { return s.db.PingContext(ctx) }

func (s *Store) ConsoleState(ctx context.Context, userID uint64) (domain.ConsoleState, error) {
	var result domain.ConsoleState
	var raw []byte
	err := s.db.QueryRowContext(ctx, `SELECT revision,state_json,updated_at
		FROM console_states WHERE user_id=?`, userID).Scan(&result.Revision, &raw, &result.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ConsoleState{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.ConsoleState{}, err
	}
	result.State = json.RawMessage(raw)
	return result, nil
}

func (s *Store) SaveConsoleState(ctx context.Context, userID, expectedRevision uint64, operation string, state json.RawMessage) (domain.ConsoleState, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.ConsoleState{}, err
	}
	defer tx.Rollback()

	var current uint64
	err = tx.QueryRowContext(ctx, "SELECT revision FROM console_states WHERE user_id=? FOR UPDATE", userID).Scan(&current)
	if errors.Is(err, sql.ErrNoRows) {
		if expectedRevision != 0 {
			return domain.ConsoleState{}, domain.ErrConflict
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO console_states(user_id,revision,state_json)
			VALUES(?,1,?)`, userID, []byte(state)); err != nil {
			if isDuplicate(err) {
				return domain.ConsoleState{}, domain.ErrConflict
			}
			return domain.ConsoleState{}, err
		}
		current = 1
	} else if err != nil {
		return domain.ConsoleState{}, err
	} else {
		if current != expectedRevision {
			return domain.ConsoleState{}, domain.ErrConflict
		}
		current++
		result, updateErr := tx.ExecContext(ctx, `UPDATE console_states SET revision=?,state_json=?
			WHERE user_id=? AND revision=?`, current, []byte(state), userID, expectedRevision)
		if updateErr != nil {
			return domain.ConsoleState{}, updateErr
		}
		rows, updateErr := result.RowsAffected()
		if updateErr != nil {
			return domain.ConsoleState{}, updateErr
		}
		if rows != 1 {
			return domain.ConsoleState{}, domain.ErrConflict
		}
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO console_state_changes
		(user_id,revision,operation,state_sha256) VALUES(?,?,?,SHA2(?,256))`,
		userID, current, operation, []byte(state)); err != nil {
		if isDuplicate(err) {
			return domain.ConsoleState{}, domain.ErrConflict
		}
		return domain.ConsoleState{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.ConsoleState{}, err
	}
	return domain.ConsoleState{Revision: current, State: state, UpdatedAt: time.Now()}, nil
}

func (s *Store) CreateUser(ctx context.Context, user domain.User) (domain.User, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.User{}, err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, `INSERT INTO users(public_id,email,password_hash,display_name,role,status)
		VALUES(?,?,?,?,?,?)`, user.PublicID, user.Email, user.PasswordHash, user.DisplayName, user.Role, user.Status)
	if err != nil {
		if isDuplicate(err) {
			return domain.User{}, domain.ErrConflict
		}
		return domain.User{}, err
	}
	user.ID, err = lastInsertID(result)
	if err != nil {
		return domain.User{}, err
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO wallets(user_id,currency,balance) VALUES(?,'USDT',0)", user.ID); err != nil {
		return domain.User{}, err
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO resource_groups(user_id,name,description) VALUES(?,'default','Default resource group')", user.ID); err != nil {
		return domain.User{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.User{}, err
	}
	user.CreatedAt = time.Now().UTC()
	return user, nil
}

func (s *Store) UserByEmail(ctx context.Context, email string) (domain.User, error) {
	return scanUser(s.db.QueryRowContext(ctx, `SELECT id,public_id,email,password_hash,display_name,role,status,created_at
		FROM users WHERE email=? LIMIT 1`, email))
}

func (s *Store) UserByID(ctx context.Context, id uint64) (domain.User, error) {
	return scanUser(s.db.QueryRowContext(ctx, `SELECT id,public_id,email,password_hash,display_name,role,status,created_at
		FROM users WHERE id=? LIMIT 1`, id))
}

func scanUser(row *sql.Row) (domain.User, error) {
	var user domain.User
	err := row.Scan(&user.ID, &user.PublicID, &user.Email, &user.PasswordHash, &user.DisplayName, &user.Role, &user.Status, &user.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.User{}, domain.ErrNotFound
	}
	return user, err
}

func (s *Store) Regions(ctx context.Context) ([]domain.Region, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT code,name,country,status FROM regions WHERE status <> 'disabled' ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]domain.Region, 0)
	for rows.Next() {
		var item domain.Region
		if err := rows.Scan(&item.Code, &item.Name, &item.Country, &item.Status); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (s *Store) ResourceGroups(ctx context.Context, userID uint64) ([]domain.ResourceGroup, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT name,description FROM resource_groups
		WHERE user_id=? ORDER BY id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]domain.ResourceGroup, 0)
	for rows.Next() {
		var item domain.ResourceGroup
		if err := rows.Scan(&item.Name, &item.Description); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (s *Store) Offerings(ctx context.Context, category, region string) ([]domain.Offering, error) {
	query := `SELECT o.id,o.code,o.name,o.category,r.code,r.name,o.zone,o.cpu_model,o.vcpu,o.memory_gib,
		o.gpu_model,o.gpu_count,o.gpu_memory_gib,o.disk_gib,o.network_mbps,o.price_hourly,o.price_monthly,
		o.currency,o.stock,o.status FROM offerings o JOIN regions r ON r.id=o.region_id WHERE o.status <> 'disabled'`
	args := make([]any, 0, 2)
	if category != "" {
		query += " AND o.category=?"
		args = append(args, category)
	}
	if region != "" {
		query += " AND r.code=?"
		args = append(args, region)
	}
	query += " ORDER BY o.category,o.price_hourly,o.price_monthly"
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]domain.Offering, 0)
	for rows.Next() {
		var item domain.Offering
		if err := rows.Scan(&item.ID, &item.Code, &item.Name, &item.Category, &item.RegionCode, &item.RegionName,
			&item.Zone, &item.CPUModel, &item.VCPU, &item.MemoryGiB, &item.GPUModel, &item.GPUCount,
			&item.GPUMemoryGiB, &item.DiskGiB, &item.NetworkMbps, &item.PriceHourly, &item.PriceMonthly,
			&item.Currency, &item.Stock, &item.Status); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (s *Store) Models(ctx context.Context, modelType, query string) ([]domain.Model, error) {
	sqlQuery := `SELECT code,name,provider,model_type,context_tokens,input_price_million,output_price_million,
		average_latency_ms,status FROM models WHERE status <> 'disabled'`
	args := make([]any, 0, 2)
	if modelType != "" {
		sqlQuery += " AND model_type=?"
		args = append(args, modelType)
	}
	if query != "" {
		sqlQuery += " AND (name LIKE ? OR provider LIKE ?)"
		like := "%" + query + "%"
		args = append(args, like, like)
	}
	sqlQuery += " ORDER BY provider,name"
	rows, err := s.db.QueryContext(ctx, sqlQuery, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]domain.Model, 0)
	for rows.Next() {
		var item domain.Model
		if err := rows.Scan(&item.Code, &item.Name, &item.Provider, &item.Type, &item.ContextTokens,
			&item.InputPriceMillion, &item.OutputPriceMillion, &item.AverageLatencyMS, &item.Status); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

type Purchase struct {
	UserID         uint64
	OrderID        uint64
	OrderPublicID  string
	OfferingCode   string
	Names          []string
	PublicIDs      []string
	BillingMode    string
	Duration       uint
	Image          string
	VPC            string
	PrivateIP      *string
	AutoRenew      bool
	ResourceGroup  string
	TransactionID  string
	IdempotencyKey string
}

type InstanceProvider struct {
	Name              string
	ResourceID        string
	Region            string
	ProviderAccountID string
}

type ProviderResource struct {
	PublicID           string `json:"public_id"`
	ResourceType       string `json:"resource_type"`
	ProviderName       string `json:"provider_name"`
	ProviderAccountID  string `json:"provider_account_id,omitempty"`
	ProviderResourceID string `json:"provider_resource_id"`
	RegionID           string `json:"region_id"`
	Status             string `json:"status"`
}

func (s *Store) RecordProviderResource(ctx context.Context, userID uint64, resource ProviderResource) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO provider_resources
		(public_id,user_id,resource_type,provider_name,provider_resource_id,region_id,status)
		VALUES(?,?,?,?,?,?,?)`, resource.PublicID, userID, resource.ResourceType, resource.ProviderName,
		resource.ProviderResourceID, nullIfEmpty(resource.RegionID), resource.Status)
	if isDuplicate(err) {
		return domain.ErrConflict
	}
	return err
}

func (s *Store) ProviderResource(ctx context.Context, userID uint64, resourceType, publicID string) (ProviderResource, error) {
	var resource ProviderResource
	err := s.db.QueryRowContext(ctx, `SELECT pr.public_id,pr.resource_type,pr.provider_name,COALESCE(a.public_id,''),pr.provider_resource_id,
		COALESCE(pr.region_id,''),pr.status FROM provider_resources pr LEFT JOIN provider_accounts a ON a.id=pr.provider_account_id WHERE pr.user_id=? AND pr.resource_type=? AND pr.public_id=?`, userID, resourceType, publicID).
		Scan(&resource.PublicID, &resource.ResourceType, &resource.ProviderName, &resource.ProviderAccountID, &resource.ProviderResourceID, &resource.RegionID, &resource.Status)
	if errors.Is(err, sql.ErrNoRows) {
		return ProviderResource{}, domain.ErrNotFound
	}
	return resource, err
}

// ProviderResourceByProviderID resolves an Alibaba resource back to the
// platform public id when reconciling provider list responses.
func (s *Store) ProviderResourceByProviderID(ctx context.Context, userID uint64, resourceType, providerID string) (ProviderResource, error) {
	var resource ProviderResource
	err := s.db.QueryRowContext(ctx, `SELECT pr.public_id,pr.resource_type,pr.provider_name,COALESCE(a.public_id,''),pr.provider_resource_id,
		COALESCE(pr.region_id,''),pr.status FROM provider_resources pr LEFT JOIN provider_accounts a ON a.id=pr.provider_account_id WHERE pr.user_id=? AND pr.resource_type=? AND pr.provider_resource_id=?`, userID, resourceType, providerID).
		Scan(&resource.PublicID, &resource.ResourceType, &resource.ProviderName, &resource.ProviderAccountID, &resource.ProviderResourceID, &resource.RegionID, &resource.Status)
	if errors.Is(err, sql.ErrNoRows) {
		return ProviderResource{}, domain.ErrNotFound
	}
	return resource, err
}

func (s *Store) DeleteProviderResource(ctx context.Context, userID uint64, resourceType, publicID string) error {
	result, err := s.db.ExecContext(ctx, "DELETE FROM provider_resources WHERE user_id=? AND resource_type=? AND public_id=?", userID, resourceType, publicID)
	return affectedOrNotFound(result, err)
}

func (s *Store) ProviderResources(ctx context.Context, userID uint64, resourceType string) ([]ProviderResource, error) {
	query := `SELECT pr.public_id,pr.resource_type,pr.provider_name,COALESCE(a.public_id,''),pr.provider_resource_id,COALESCE(pr.region_id,''),pr.status
		FROM provider_resources pr LEFT JOIN provider_accounts a ON a.id=pr.provider_account_id WHERE pr.user_id=?`
	args := []any{userID}
	if resourceType != "" {
		query += " AND pr.resource_type=?"
		args = append(args, resourceType)
	}
	query += " ORDER BY created_at DESC"
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]ProviderResource, 0)
	for rows.Next() {
		var item ProviderResource
		if err := rows.Scan(&item.PublicID, &item.ResourceType, &item.ProviderName, &item.ProviderAccountID, &item.ProviderResourceID, &item.RegionID, &item.Status); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

type OrderDraft struct {
	UserID         uint64
	PublicID       string
	OfferingCode   string
	ResourceName   string
	BillingMode    string
	Duration       uint
	Quantity       uint
	Image          string
	VPC            string
	PrivateIP      *string
	AutoRenew      bool
	ResourceGroup  string
	IdempotencyKey string
}

type OrderPayment struct {
	OrderID       uint64
	OfferingCode  string
	ResourceName  string
	BillingMode   string
	Duration      uint
	Quantity      uint
	Image         string
	VPC           string
	PrivateIP     *string
	AutoRenew     bool
	ResourceGroup string
}

func (s *Store) CreateOrder(ctx context.Context, d OrderDraft) (domain.Order, error) {
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return domain.Order{}, err
	}
	defer tx.Rollback()
	var offeringID uint64
	var stock uint
	var hourly, monthly sql.NullFloat64
	var currency string
	err = tx.QueryRowContext(ctx, `SELECT id,stock,price_hourly,price_monthly,currency FROM offerings
		WHERE code=? AND status='active' LIMIT 1`, d.OfferingCode).Scan(&offeringID, &stock, &hourly, &monthly, &currency)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Order{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Order{}, err
	}
	if stock < d.Quantity {
		return domain.Order{}, domain.ErrOutOfStock
	}
	var basePrice float64
	if d.BillingMode == "hourly" && hourly.Valid {
		basePrice = hourly.Float64
	} else if d.BillingMode == "monthly" && monthly.Valid {
		basePrice = monthly.Float64
	} else {
		return domain.Order{}, domain.ErrInvalidInput
	}
	unitPrice := basePrice * float64(max(d.Duration, 1))
	total := unitPrice * float64(d.Quantity)
	var resourceGroupID uint64
	if err := tx.QueryRowContext(ctx, `SELECT id FROM resource_groups WHERE user_id=?
		ORDER BY name=? DESC,id LIMIT 1`, d.UserID, d.ResourceGroup).Scan(&resourceGroupID); err != nil {
		return domain.Order{}, domain.ErrInvalidInput
	}
	result, err := tx.ExecContext(ctx, `INSERT INTO orders
		(public_id,user_id,order_type,status,original_amount,discount_amount,final_amount,currency,idempotency_key)
		VALUES(?,?,'purchase','pending_payment',?,0,?,?,?)`, d.PublicID, d.UserID, total, total, currency, d.IdempotencyKey)
	if err != nil {
		if isDuplicate(err) {
			return domain.Order{}, domain.ErrConflict
		}
		return domain.Order{}, err
	}
	orderID, err := lastInsertID(result)
	if err != nil {
		return domain.Order{}, err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO order_items
		(order_id,offering_id,resource_name,quantity,billing_mode,duration,unit_price,amount,image,vpc,private_ip,auto_renew,resource_group_id)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)`, orderID, offeringID, d.ResourceName, d.Quantity, d.BillingMode,
		d.Duration, unitPrice, total, d.Image, d.VPC, d.PrivateIP, d.AutoRenew, resourceGroupID)
	if err != nil {
		return domain.Order{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.Order{}, err
	}
	return s.Order(ctx, d.UserID, d.PublicID)
}

func (s *Store) Orders(ctx context.Context, userID uint64, status, query string) ([]domain.Order, error) {
	where := "o.user_id=?"
	args := []any{userID}
	if status != "" {
		where += " AND o.status=?"
		args = append(args, status)
	}
	if query != "" {
		where += " AND (o.public_id LIKE ? OR oi.resource_name LIKE ? OR off.name LIKE ?)"
		like := "%" + query + "%"
		args = append(args, like, like, like)
	}
	return s.queryOrders(ctx, where, args)
}

func (s *Store) Order(ctx context.Context, userID uint64, publicID string) (domain.Order, error) {
	items, err := s.queryOrders(ctx, "o.user_id=? AND o.public_id=?", []any{userID, publicID})
	if err != nil {
		return domain.Order{}, err
	}
	if len(items) == 0 {
		return domain.Order{}, domain.ErrNotFound
	}
	return items[0], nil
}

func (s *Store) queryOrders(ctx context.Context, where string, args []any) ([]domain.Order, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT o.id,o.public_id,o.order_type,o.status,
		CASE WHEN off.category='gpu' THEN 'GPU server' ELSE 'Compute instance' END,oi.resource_name,
		off.code,off.name,r.name,off.zone,oi.quantity,oi.billing_mode,oi.duration,oi.unit_price,
		o.original_amount,o.discount_amount,o.final_amount,o.currency,o.payment_method,
		o.created_at,o.paid_at,o.effective_at,o.finished_at
		FROM orders o JOIN order_items oi ON oi.order_id=o.id JOIN offerings off ON off.id=oi.offering_id
		JOIN regions r ON r.id=off.region_id WHERE `+where+` ORDER BY o.created_at DESC`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]domain.Order, 0)
	for rows.Next() {
		var item domain.Order
		if err := rows.Scan(&item.ID, &item.PublicID, &item.Type, &item.Status, &item.ResourceType,
			&item.ResourceName, &item.OfferingCode, &item.OfferingName, &item.Region, &item.Zone,
			&item.Quantity, &item.BillingMode, &item.Duration, &item.UnitPrice, &item.OriginalAmount,
			&item.DiscountAmount, &item.FinalAmount, &item.Currency, &item.PaymentMethod, &item.CreatedAt,
			&item.PaidAt, &item.EffectiveAt, &item.FinishedAt); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (s *Store) OrderForPayment(ctx context.Context, userID uint64, publicID string) (OrderPayment, error) {
	var item OrderPayment
	err := s.db.QueryRowContext(ctx, `SELECT o.id,off.code,oi.resource_name,oi.billing_mode,oi.duration,
		oi.quantity,oi.image,oi.vpc,oi.private_ip,oi.auto_renew,rg.name
		FROM orders o JOIN order_items oi ON oi.order_id=o.id JOIN offerings off ON off.id=oi.offering_id
		LEFT JOIN resource_groups rg ON rg.id=oi.resource_group_id
		WHERE o.user_id=? AND o.public_id=? AND o.status='pending_payment' LIMIT 1`, userID, publicID).
		Scan(&item.OrderID, &item.OfferingCode, &item.ResourceName, &item.BillingMode, &item.Duration,
			&item.Quantity, &item.Image, &item.VPC, &item.PrivateIP, &item.AutoRenew, &item.ResourceGroup)
	if errors.Is(err, sql.ErrNoRows) {
		return OrderPayment{}, domain.ErrNotFound
	}
	return item, err
}

func (s *Store) PurchaseInstances(ctx context.Context, p Purchase) ([]domain.Instance, error) {
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var lockedOrderTotal float64
	var lockedOrderCurrency string
	if p.OrderID > 0 {
		var status string
		if err := tx.QueryRowContext(ctx, "SELECT status,final_amount,currency FROM orders WHERE id=? AND user_id=? FOR UPDATE", p.OrderID, p.UserID).
			Scan(&status, &lockedOrderTotal, &lockedOrderCurrency); err != nil {
			return nil, domain.ErrNotFound
		}
		if status != "pending_payment" {
			return nil, domain.ErrConflict
		}
	}

	var offeringID uint64
	var stock uint
	var hourly, monthly sql.NullFloat64
	var currency string
	err = tx.QueryRowContext(ctx, `SELECT id,stock,price_hourly,price_monthly,currency FROM offerings
		WHERE code=? AND status='active' LIMIT 1 FOR UPDATE`, p.OfferingCode).Scan(&offeringID, &stock, &hourly, &monthly, &currency)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	quantity := uint(len(p.Names))
	if quantity == 0 || stock < quantity {
		return nil, domain.ErrOutOfStock
	}
	var unitPrice float64
	if p.BillingMode == "hourly" && hourly.Valid {
		unitPrice = hourly.Float64 * float64(max(p.Duration, 1))
	} else if p.BillingMode == "monthly" && monthly.Valid {
		unitPrice = monthly.Float64 * float64(max(p.Duration, 1))
	} else {
		return nil, domain.ErrInvalidInput
	}
	total := unitPrice * float64(quantity)
	if p.OrderID > 0 && (lockedOrderCurrency != currency || fmt.Sprintf("%.8f", lockedOrderTotal) != fmt.Sprintf("%.8f", total)) {
		return nil, domain.ErrConflict
	}
	var resourceGroupID uint64
	var resourceGroupName string
	if err := tx.QueryRowContext(ctx, `SELECT id,name FROM resource_groups WHERE user_id=?
		ORDER BY name=? DESC,id LIMIT 1`, p.UserID, p.ResourceGroup).Scan(&resourceGroupID, &resourceGroupName); err != nil {
		return nil, domain.ErrInvalidInput
	}
	if p.OrderID == 0 {
		result, err := tx.ExecContext(ctx, `INSERT INTO orders
			(public_id,user_id,order_type,status,original_amount,discount_amount,final_amount,currency,idempotency_key)
			VALUES(?,?,'purchase','processing',?,0,?,?,?)`, p.OrderPublicID, p.UserID, total, total, currency, p.IdempotencyKey)
		if err != nil {
			if isDuplicate(err) {
				return nil, domain.ErrConflict
			}
			return nil, err
		}
		p.OrderID, err = lastInsertID(result)
		if err != nil {
			return nil, err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO order_items
			(order_id,offering_id,resource_name,quantity,billing_mode,duration,unit_price,amount,image,vpc,private_ip,auto_renew,resource_group_id)
			VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)`, p.OrderID, offeringID, p.Names[0], quantity, p.BillingMode,
			p.Duration, unitPrice, total, p.Image, p.VPC, p.PrivateIP, p.AutoRenew, resourceGroupID)
		if err != nil {
			return nil, err
		}
	}

	var walletID uint64
	var balance float64
	err = tx.QueryRowContext(ctx, "SELECT id,balance FROM wallets WHERE user_id=? AND currency=? FOR UPDATE", p.UserID, currency).Scan(&walletID, &balance)
	if errors.Is(err, sql.ErrNoRows) || balance < total {
		return nil, domain.ErrInsufficientFunds
	}
	if err != nil {
		return nil, err
	}
	newBalance := balance - total
	if _, err := tx.ExecContext(ctx, "UPDATE wallets SET balance=?,version=version+1 WHERE id=?", newBalance, walletID); err != nil {
		return nil, err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO wallet_transactions
		(public_id,wallet_id,kind,amount,balance_after,reference_type,reference_id,idempotency_key,description)
		VALUES(?,?,'charge',?,?,?,?,?,?)`, p.TransactionID, walletID, -total, newBalance, "instance_purchase",
		strings.Join(p.PublicIDs, ","), nullIfEmpty(p.IdempotencyKey), "Compute instance purchase")
	if err != nil {
		if isDuplicate(err) {
			return nil, domain.ErrConflict
		}
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, "UPDATE offerings SET stock=stock-? WHERE id=?", quantity, offeringID); err != nil {
		return nil, err
	}
	for index, name := range p.Names {
		var expires any
		if p.BillingMode == "monthly" {
			expires = time.Now().UTC().AddDate(0, int(max(p.Duration, 1)), 0)
		} else {
			expires = time.Now().UTC().Add(time.Duration(max(p.Duration, 1)) * time.Hour)
		}
		result, err := tx.ExecContext(ctx, `INSERT INTO instances
			(public_id,user_id,offering_id,resource_group_id,order_id,name,status,billing_mode,duration_months,auto_renew,image,vpc,private_ip,expires_at)
			VALUES(?,?,?,?,?,?,'stopped',?,?,?,?,?,?,?)`,
			p.PublicIDs[index], p.UserID, offeringID, resourceGroupID, p.OrderID, name, p.BillingMode,
			nullUint(p.BillingMode == "monthly", p.Duration), p.AutoRenew, p.Image, p.VPC, p.PrivateIP, expires)
		if err != nil {
			return nil, err
		}
		instanceID, err := lastInsertID(result)
		if err != nil {
			return nil, err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO instance_events(instance_id,actor_user_id,action,to_status)
			VALUES(?,?,'create','stopped')`, instanceID, p.UserID); err != nil {
			return nil, err
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE orders SET status='successful',payment_method='balance',
		paid_at=NOW(6),effective_at=NOW(6),finished_at=NOW(6) WHERE id=?`, p.OrderID); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.InstancesByPublicIDs(ctx, p.UserID, p.PublicIDs)
}

func (s *Store) Instances(ctx context.Context, userID uint64, status, query string) ([]domain.Instance, error) {
	// Backfill snapshots created before the projection was introduced, then
	// serve the same instances table for local and synchronized resources.
	if err := s.MaterializeProviderSyncInstances(ctx, ""); err != nil {
		return nil, err
	}
	where := "i.user_id=? AND i.deleted_at IS NULL"
	args := []any{userID}
	if status != "" {
		where += " AND i.status=?"
		args = append(args, status)
	}
	if query != "" {
		where += " AND (i.name LIKE ? OR i.public_id LIKE ? OR i.public_ip LIKE ?)"
		like := "%" + query + "%"
		args = append(args, like, like, like)
	}
	return s.queryInstances(ctx, where, args)
}

func (s *Store) InstancesByPublicIDs(ctx context.Context, userID uint64, ids []string) ([]domain.Instance, error) {
	if len(ids) == 0 {
		return []domain.Instance{}, nil
	}
	placeholders := strings.TrimRight(strings.Repeat("?,", len(ids)), ",")
	args := []any{userID}
	for _, id := range ids {
		args = append(args, id)
	}
	return s.queryInstances(ctx, "i.user_id=? AND i.public_id IN ("+placeholders+")", args)
}

func (s *Store) SetInstanceProviders(ctx context.Context, userID uint64, ids []string, providers []InstanceProvider) error {
	if len(ids) != len(providers) || len(ids) == 0 {
		return domain.ErrInvalidInput
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for index, publicID := range ids {
		result, updateErr := tx.ExecContext(ctx, `UPDATE instances SET provider_name=?,provider_resource_id=?,provider_region=?,provider_status='creating',last_synced_at=NOW(6)
			WHERE user_id=? AND public_id=? AND deleted_at IS NULL`, providers[index].Name, providers[index].ResourceID, providers[index].Region, userID, publicID)
		if updateErr != nil {
			return updateErr
		}
		if affected, affectedErr := result.RowsAffected(); affectedErr != nil {
			return affectedErr
		} else if affected != 1 {
			return domain.ErrNotFound
		}
	}
	return tx.Commit()
}

func (s *Store) InstanceProvider(ctx context.Context, userID uint64, publicID string) (InstanceProvider, error) {
	var item InstanceProvider
	err := s.db.QueryRowContext(ctx, `SELECT COALESCE(i.provider_name,''),COALESCE(i.provider_resource_id,''),COALESCE(i.provider_region,''),COALESCE(a.public_id,'')
		FROM instances i LEFT JOIN provider_accounts a ON a.id=i.provider_account_id WHERE i.user_id=? AND i.public_id=? AND i.deleted_at IS NULL`, userID, publicID).
		Scan(&item.Name, &item.ResourceID, &item.Region, &item.ProviderAccountID)
	if errors.Is(err, sql.ErrNoRows) {
		return InstanceProvider{}, domain.ErrNotFound
	}
	return item, err
}

func (s *Store) InstancePublicIDByProviderID(ctx context.Context, userID uint64, providerID string) (string, error) {
	var publicID string
	err := s.db.QueryRowContext(ctx, `SELECT public_id FROM instances WHERE user_id=? AND provider_resource_id=? AND deleted_at IS NULL`, userID, providerID).Scan(&publicID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", domain.ErrNotFound
	}
	return publicID, err
}

func (s *Store) queryInstances(ctx context.Context, where string, args []any) ([]domain.Instance, error) {
	query := `SELECT i.id,i.public_id,i.user_id,i.offering_id,o.code,o.name,i.name,i.status,r.name,o.zone,
		CONCAT(COALESCE(o.gpu_model,o.cpu_model),' · ',o.vcpu,'C ',o.memory_gib,'G'),o.disk_gib,i.image,
		i.public_ip,i.private_ip,i.billing_mode,
		CASE WHEN i.billing_mode='hourly' THEN o.price_hourly ELSE o.price_monthly END,o.currency,
		i.duration_months,i.auto_renew,i.vpc,i.expires_at,i.created_at,i.updated_at,
		COALESCE(i.provider_name,''),COALESCE(i.provider_resource_id,''),COALESCE(a.public_id,''),COALESCE(i.provider_status,''),COALESCE(i.provider_metadata,JSON_OBJECT())
		FROM instances i JOIN offerings o ON o.id=i.offering_id JOIN regions r ON r.id=o.region_id LEFT JOIN provider_accounts a ON a.id=i.provider_account_id WHERE ` + where + ` ORDER BY i.created_at DESC`
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]domain.Instance, 0)
	for rows.Next() {
		var item domain.Instance
		var providerMetadata []byte
		if err := rows.Scan(&item.ID, &item.PublicID, &item.UserID, &item.OfferingID, &item.OfferingCode,
			&item.OfferingName, &item.Name, &item.Status, &item.Region, &item.Zone, &item.Spec, &item.DiskGiB,
			&item.Image, &item.PublicIP, &item.PrivateIP, &item.BillingMode, &item.Price, &item.Currency,
			&item.DurationMonths, &item.AutoRenew, &item.VPC, &item.ExpiresAt, &item.CreatedAt, &item.UpdatedAt,
			&item.ProviderName, &item.ProviderResourceID, &item.ProviderAccountID, &item.ProviderStatus, &providerMetadata); err != nil {
			return nil, err
		}
		var network struct {
			Subnet           string   `json:"vswitch_id"`
			NetworkType      string   `json:"network_type"`
			Bandwidth        float64  `json:"public_bandwidth_in_mbps"`
			BandwidthOut     float64  `json:"public_bandwidth_out_mbps"`
			SecurityGroupIDs []string `json:"security_group_ids"`
		}
		if err := json.Unmarshal(providerMetadata, &network); err == nil {
			item.Subnet = network.Subnet
			item.NetworkType = network.NetworkType
			if network.Bandwidth > 0 {
				item.Bandwidth = uint(network.Bandwidth)
			}
			if network.BandwidthOut > 0 {
				item.BandwidthOut = uint(network.BandwidthOut)
			}
			item.SecurityGroupIDs = network.SecurityGroupIDs
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (s *Store) UpdateInstance(ctx context.Context, userID uint64, publicID, name string, autoRenew *bool) error {
	if name == "" && autoRenew == nil {
		return domain.ErrInvalidInput
	}
	parts := make([]string, 0, 2)
	args := make([]any, 0, 4)
	if name != "" {
		parts = append(parts, "name=?")
		args = append(args, name)
	}
	if autoRenew != nil {
		parts = append(parts, "auto_renew=?")
		args = append(args, *autoRenew)
	}
	args = append(args, userID, publicID)
	result, err := s.db.ExecContext(ctx, "UPDATE instances SET "+strings.Join(parts, ",")+" WHERE user_id=? AND public_id=? AND deleted_at IS NULL", args...)
	return s.updateOrNotFound(ctx, result, err, "SELECT 1 FROM instances WHERE user_id=? AND public_id=? AND deleted_at IS NULL", userID, publicID)
}

func (s *Store) InstanceAction(ctx context.Context, userID uint64, publicID, action string) error {
	transitions := map[string][2]string{
		"start": {"stopped", "running"},
		"stop":  {"running", "stopped"},
	}
	transition, ok := transitions[action]
	if !ok {
		return domain.ErrInvalidInput
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var id uint64
	var current string
	if err := tx.QueryRowContext(ctx, "SELECT id,status FROM instances WHERE user_id=? AND public_id=? AND deleted_at IS NULL FOR UPDATE", userID, publicID).Scan(&id, &current); errors.Is(err, sql.ErrNoRows) {
		return domain.ErrNotFound
	} else if err != nil {
		return err
	}
	if current != transition[0] {
		return domain.ErrConflict
	}
	if _, err := tx.ExecContext(ctx, "UPDATE instances SET status=?,started_at=IF(?='running',NOW(6),started_at) WHERE id=?", transition[1], transition[1], id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO instance_events(instance_id,actor_user_id,action,from_status,to_status)
		VALUES(?,?,?,?,?)`, id, userID, action, current, transition[1]); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) DeleteInstance(ctx context.Context, userID uint64, publicID string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var instanceID, offeringID uint64
	var current string
	if err := tx.QueryRowContext(ctx, `SELECT id,offering_id,status FROM instances
		WHERE user_id=? AND public_id=? AND deleted_at IS NULL FOR UPDATE`, userID, publicID).
		Scan(&instanceID, &offeringID, &current); errors.Is(err, sql.ErrNoRows) {
		return domain.ErrNotFound
	} else if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "UPDATE instances SET status='deleted',deleted_at=NOW(6) WHERE id=?", instanceID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "UPDATE offerings SET stock=stock+1 WHERE id=?", offeringID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO instance_events(instance_id,actor_user_id,action,from_status,to_status)
		VALUES(?,?,'delete',?,'deleted')`, instanceID, userID, current); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) Wallet(ctx context.Context, userID uint64) (domain.Wallet, error) {
	var wallet domain.Wallet
	err := s.db.QueryRowContext(ctx, "SELECT currency,balance,version FROM wallets WHERE user_id=? AND currency='USDT'", userID).
		Scan(&wallet.Currency, &wallet.Balance, &wallet.Version)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Wallet{}, domain.ErrNotFound
	}
	return wallet, err
}

func (s *Store) TopUp(ctx context.Context, userID uint64, publicID, idempotencyKey string, amount float64) (domain.Wallet, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Wallet{}, err
	}
	defer tx.Rollback()
	var walletID, version uint64
	var balance float64
	if err := tx.QueryRowContext(ctx, "SELECT id,balance,version FROM wallets WHERE user_id=? AND currency='USDT' FOR UPDATE", userID).
		Scan(&walletID, &balance, &version); err != nil {
		return domain.Wallet{}, err
	}
	newBalance := balance + amount
	if _, err := tx.ExecContext(ctx, "UPDATE wallets SET balance=?,version=version+1 WHERE id=?", newBalance, walletID); err != nil {
		return domain.Wallet{}, err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO wallet_transactions
		(public_id,wallet_id,kind,amount,balance_after,idempotency_key,description)
		VALUES(?,?,'topup',?,?,?,'Wallet top-up')`, publicID, walletID, amount, newBalance, idempotencyKey)
	if err != nil {
		if isDuplicate(err) {
			return domain.Wallet{}, domain.ErrConflict
		}
		return domain.Wallet{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.Wallet{}, err
	}
	return domain.Wallet{Currency: "USDT", Balance: newBalance, Version: version + 1}, nil
}

func (s *Store) WalletTransactions(ctx context.Context, userID uint64, limit int) ([]domain.WalletTransaction, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT t.public_id,t.kind,t.amount,t.balance_after,t.description,t.created_at
		FROM wallet_transactions t JOIN wallets w ON w.id=t.wallet_id WHERE w.user_id=? ORDER BY t.created_at DESC LIMIT ?`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]domain.WalletTransaction, 0)
	for rows.Next() {
		var item domain.WalletTransaction
		if err := rows.Scan(&item.PublicID, &item.Kind, &item.Amount, &item.BalanceAfter, &item.Description, &item.CreatedAt); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (s *Store) APIKeys(ctx context.Context, userID uint64) ([]domain.APIKey, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT public_id,name,key_prefix,permission_scope,monthly_limit,monthly_used,status,last_used_at,expires_at,created_at
		FROM api_keys WHERE user_id=? ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]domain.APIKey, 0)
	for rows.Next() {
		var item domain.APIKey
		if err := rows.Scan(&item.PublicID, &item.Name, &item.KeyPrefix, &item.PermissionScope, &item.MonthlyLimit,
			&item.MonthlyUsed, &item.Status, &item.LastUsedAt, &item.ExpiresAt, &item.CreatedAt); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (s *Store) CreateAPIKey(ctx context.Context, userID uint64, key domain.APIKey, hash string) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO api_keys
		(public_id,user_id,name,key_prefix,secret_hash,permission_scope,monthly_limit,status,expires_at)
		VALUES(?,?,?,?,?,?,?,?,?)`, key.PublicID, userID, key.Name, key.KeyPrefix, hash, key.PermissionScope,
		key.MonthlyLimit, key.Status, key.ExpiresAt)
	if isDuplicate(err) {
		return domain.ErrConflict
	}
	return err
}

func (s *Store) UpdateAPIKey(ctx context.Context, userID uint64, publicID, name, scope, status string, limit *float64) error {
	result, err := s.db.ExecContext(ctx, `UPDATE api_keys SET name=?,permission_scope=?,monthly_limit=?,status=?
		WHERE user_id=? AND public_id=? AND status <> 'revoked'`, name, scope, limit, status, userID, publicID)
	return s.updateOrNotFound(ctx, result, err, "SELECT 1 FROM api_keys WHERE user_id=? AND public_id=? AND status <> 'revoked'", userID, publicID)
}

func (s *Store) RevokeAPIKey(ctx context.Context, userID uint64, publicID string) error {
	result, err := s.db.ExecContext(ctx, "UPDATE api_keys SET status='revoked' WHERE user_id=? AND public_id=? AND status <> 'revoked'", userID, publicID)
	return affectedOrNotFound(result, err)
}

func (s *Store) Dashboard(ctx context.Context, userID uint64) (domain.Dashboard, error) {
	var result domain.Dashboard
	err := s.db.QueryRowContext(ctx, `SELECT
		COALESCE((SELECT balance FROM wallets WHERE user_id=u.id AND currency='USDT'),0),
		'USDT',
		(SELECT COUNT(*) FROM instances WHERE user_id=u.id AND deleted_at IS NULL),
		(SELECT COUNT(*) FROM instances WHERE user_id=u.id AND status='running' AND deleted_at IS NULL),
		(SELECT COUNT(*) FROM monitor_alerts WHERE user_id=u.id AND status='open'),
		(SELECT COUNT(*) FROM notifications WHERE user_id=u.id AND is_read=FALSE),
		COALESCE((SELECT SUM(cost) FROM model_usage_daily WHERE user_id=u.id AND usage_date >= DATE_FORMAT(CURRENT_DATE,'%Y-%m-01')),0)
		FROM users u WHERE u.id=?`, userID).Scan(&result.Balance, &result.Currency, &result.InstanceTotal,
		&result.RunningInstances, &result.OpenAlerts, &result.UnreadNotifications, &result.MonthlyModelCost)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Dashboard{}, domain.ErrNotFound
	}
	return result, err
}

func isDuplicate(err error) bool {
	var mysqlErr *mysql.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == 1062
}

func lastInsertID(result sql.Result) (uint64, error) {
	id, err := result.LastInsertId()
	return uint64(id), err
}

func affectedOrNotFound(result sql.Result, err error) error {
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// updateOrNotFound treats an idempotent UPDATE as success when the target
// row still exists. MySQL reports zero affected rows when all submitted
// values already match the stored values.
func (s *Store) updateOrNotFound(ctx context.Context, result sql.Result, err error, existsQuery string, args ...any) error {
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected > 0 {
		return nil
	}
	var marker int
	err = s.db.QueryRowContext(ctx, existsQuery, args...).Scan(&marker)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrNotFound
	}
	return err
}

func nullIfEmpty(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func nullUint(condition bool, value uint) any {
	if !condition {
		return nil
	}
	return max(value, 1)
}

func (s *Store) String() string { return fmt.Sprintf("Store(%p)", s.db) }
