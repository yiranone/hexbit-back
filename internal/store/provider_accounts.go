package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"hexbit-back/internal/domain"
)

// ProviderAccount is the public, non-secret representation of a cloud account.
// Secrets are intentionally not part of this structure and are never selected
// by the admin list endpoints.
type ProviderAccount struct {
	ID                     uint64     `json:"-"`
	PublicID               string     `json:"id"`
	ProviderName           string     `json:"provider"`
	Name                   string     `json:"name"`
	AccountID              string     `json:"account_id"`
	RegionID               string     `json:"region_id"`
	AccessKeyID            string     `json:"access_key_id"`
	HasCredentials         bool       `json:"has_credentials"`
	RoleARN                string     `json:"-"`
	RoleSessionName        string     `json:"-"`
	Endpoint               string     `json:"-"`
	DefaultInstanceType    string     `json:"-"`
	DefaultImageID         string     `json:"default_image_id"`
	DefaultVSwitchID       string     `json:"default_vswitch_id"`
	DefaultSecurityGroupID string     `json:"default_security_group_id"`
	Status                 string     `json:"status"`
	BoundUserCount         int        `json:"bound_user_count"`
	ResourceCount          int        `json:"resource_count"`
	LastTestedAt           *time.Time `json:"last_tested_at,omitempty"`
	LastTestStatus         string     `json:"last_test_status,omitempty"`
	CreatedAt              time.Time  `json:"created_at"`
	UpdatedAt              time.Time  `json:"updated_at"`
}

type ProviderAccountSecret struct {
	AccessKeySecret string
	SecurityToken   string
}

// ProviderAccountForSync returns the public account fields together with its
// write-only credential material for an internal reconciliation worker.
func (s *Store) ProviderAccountForSync(ctx context.Context, publicID string) (ProviderAccount, ProviderAccountSecret, error) {
	var item ProviderAccount
	var secret ProviderAccountSecret
	err := s.db.QueryRowContext(ctx, `SELECT a.id,a.public_id,a.provider_name,a.name,COALESCE(a.account_id,''),a.region_id,
		COALESCE(a.access_key_id,''),CASE WHEN COALESCE(a.access_key_secret,'') <> '' THEN 1 ELSE 0 END,
		COALESCE(a.role_arn,''),COALESCE(a.role_session_name,''),COALESCE(a.endpoint,''),COALESCE(a.default_instance_type,''),COALESCE(a.default_image_id,''),
		COALESCE(a.default_vswitch_id,''),COALESCE(a.default_security_group_id,''),a.status,
		(SELECT COUNT(*) FROM provider_account_users au WHERE au.provider_account_id=a.id),
		(SELECT COUNT(*) FROM provider_resources pr WHERE pr.provider_account_id=a.id) + (SELECT COUNT(*) FROM instances i WHERE i.provider_account_id=a.id AND i.deleted_at IS NULL),
		a.last_tested_at,COALESCE(a.last_test_status,''),a.created_at,a.updated_at,
		COALESCE(a.access_key_secret,''),COALESCE(a.security_token,'')
		FROM provider_accounts a WHERE a.public_id=?`, publicID).Scan(
		&item.ID, &item.PublicID, &item.ProviderName, &item.Name, &item.AccountID, &item.RegionID,
		&item.AccessKeyID, &item.HasCredentials, &item.RoleARN, &item.RoleSessionName, &item.Endpoint,
		&item.DefaultInstanceType, &item.DefaultImageID, &item.DefaultVSwitchID, &item.DefaultSecurityGroupID,
		&item.Status, &item.BoundUserCount, &item.ResourceCount, &sql.NullTime{}, &item.LastTestStatus, &item.CreatedAt, &item.UpdatedAt,
		&secret.AccessKeySecret, &secret.SecurityToken)
	if errors.Is(err, sql.ErrNoRows) {
		return ProviderAccount{}, ProviderAccountSecret{}, domain.ErrNotFound
	}
	return item, secret, err
}

type ProviderAccountUser struct {
	UserID      string    `json:"user_id"`
	Email       string    `json:"email"`
	DisplayName string    `json:"display_name"`
	Role        string    `json:"role"`
	IsDefault   bool      `json:"is_default"`
	CreatedAt   time.Time `json:"created_at"`
}

type AdminProviderResource struct {
	PublicID            string `json:"public_id"`
	UserID              string `json:"user_id"`
	ResourceType        string `json:"resource_type"`
	ProviderName        string `json:"provider_name"`
	ProviderResourceID  string `json:"provider_resource_id"`
	RegionID            string `json:"region_id"`
	Status              string `json:"status"`
	ProviderAccountID   string `json:"provider_account_id,omitempty"`
	ProviderAccountName string `json:"provider_account_name,omitempty"`
}

type AccountInput struct {
	Name                   string
	AccountID              string
	RegionID               string
	AccessKeyID            string
	AccessKeySecret        string
	SecurityToken          string
	RoleARN                string
	RoleSessionName        string
	Endpoint               string
	DefaultInstanceType    string
	DefaultImageID         string
	DefaultVSwitchID       string
	DefaultSecurityGroupID string
	Status                 string
}

type AdminUserUpdate struct {
	DisplayName  string
	Role         string
	Status       string
	PasswordHash string
}

func (s *Store) ProviderAccounts(ctx context.Context) ([]ProviderAccount, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT a.id,a.public_id,a.provider_name,a.name,COALESCE(a.account_id,''),a.region_id,
		COALESCE(a.access_key_id,''),CASE WHEN COALESCE(a.access_key_secret,'') <> '' THEN 1 ELSE 0 END,
		COALESCE(a.role_arn,''),COALESCE(a.role_session_name,''),COALESCE(a.endpoint,''),COALESCE(a.default_instance_type,''),
		COALESCE(a.default_image_id,''),COALESCE(a.default_vswitch_id,''),COALESCE(a.default_security_group_id,''),a.status,
		(SELECT COUNT(*) FROM provider_account_users au WHERE au.provider_account_id=a.id),
		(SELECT COUNT(*) FROM provider_resources pr WHERE pr.provider_account_id=a.id) +
		(SELECT COUNT(*) FROM instances i WHERE i.provider_account_id=a.id AND i.deleted_at IS NULL),
		a.last_tested_at,COALESCE(a.last_test_status,''),a.created_at,a.updated_at
		FROM provider_accounts a ORDER BY a.created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]ProviderAccount, 0)
	for rows.Next() {
		item, err := scanProviderAccount(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

type rowScanner interface{ Scan(...any) error }

func scanProviderAccount(row rowScanner) (ProviderAccount, error) {
	var item ProviderAccount
	var lastTested sql.NullTime
	if err := row.Scan(&item.ID, &item.PublicID, &item.ProviderName, &item.Name, &item.AccountID, &item.RegionID,
		&item.AccessKeyID, &item.HasCredentials, &item.RoleARN, &item.RoleSessionName, &item.Endpoint,
		&item.DefaultInstanceType, &item.DefaultImageID, &item.DefaultVSwitchID, &item.DefaultSecurityGroupID,
		&item.Status, &item.BoundUserCount, &item.ResourceCount, &lastTested, &item.LastTestStatus, &item.CreatedAt, &item.UpdatedAt); err != nil {
		return ProviderAccount{}, err
	}
	if lastTested.Valid {
		item.LastTestedAt = &lastTested.Time
	}
	return item, nil
}

func (s *Store) CreateProviderAccount(ctx context.Context, input AccountInput, createdBy uint64) (ProviderAccount, error) {
	publicID := "acc_" + randomPublicID()
	result, err := s.db.ExecContext(ctx, `INSERT INTO provider_accounts
		(public_id,provider_name,name,account_id,region_id,access_key_id,access_key_secret,security_token,role_arn,role_session_name,endpoint,
		 default_instance_type,default_image_id,default_vswitch_id,default_security_group_id,status,created_by)
		VALUES(?, 'aliyun', ?, NULLIF(?,''), ?, NULLIF(?,''), NULLIF(?,''), NULLIF(?,''), NULLIF(?,''), NULLIF(?,''), NULLIF(?,''), NULLIF(?,''), NULLIF(?,''), NULLIF(?,''), NULLIF(?,''), ?, ?)`,
		publicID, input.Name, input.AccountID, input.RegionID, input.AccessKeyID, input.AccessKeySecret, input.SecurityToken,
		input.RoleARN, input.RoleSessionName, input.Endpoint, input.DefaultInstanceType, input.DefaultImageID, input.DefaultVSwitchID,
		input.DefaultSecurityGroupID, statusOrActive(input.Status), createdBy)
	if err != nil {
		if isDuplicate(err) {
			return ProviderAccount{}, domain.ErrConflict
		}
		return ProviderAccount{}, err
	}
	id, err := lastInsertID(result)
	if err != nil {
		return ProviderAccount{}, err
	}
	return s.providerAccountByID(ctx, id)
}

func (s *Store) providerAccountByID(ctx context.Context, id uint64) (ProviderAccount, error) {
	row := s.db.QueryRowContext(ctx, `SELECT a.id,a.public_id,a.provider_name,a.name,COALESCE(a.account_id,''),a.region_id,
		COALESCE(a.access_key_id,''),CASE WHEN COALESCE(a.access_key_secret,'') <> '' THEN 1 ELSE 0 END,
		COALESCE(a.role_arn,''),COALESCE(a.role_session_name,''),COALESCE(a.endpoint,''),COALESCE(a.default_instance_type,''),COALESCE(a.default_image_id,''),
		COALESCE(a.default_vswitch_id,''),COALESCE(a.default_security_group_id,''),a.status,
		(SELECT COUNT(*) FROM provider_account_users au WHERE au.provider_account_id=a.id),
		(SELECT COUNT(*) FROM provider_resources pr WHERE pr.provider_account_id=a.id) + (SELECT COUNT(*) FROM instances i WHERE i.provider_account_id=a.id AND i.deleted_at IS NULL),
		a.last_tested_at,COALESCE(a.last_test_status,''),a.created_at,a.updated_at FROM provider_accounts a WHERE a.id=?`, id)
	return scanProviderAccount(row)
}

func (s *Store) UpdateProviderAccount(ctx context.Context, publicID string, input AccountInput) error {
	query := `UPDATE provider_accounts SET name=?,account_id=NULLIF(?,''),region_id=?,access_key_id=NULLIF(?,''),role_arn=NULLIF(?,''),role_session_name=NULLIF(?,''),endpoint=NULLIF(?,''),default_instance_type=NULLIF(?,''),default_image_id=NULLIF(?,''),default_vswitch_id=NULLIF(?,''),default_security_group_id=NULLIF(?,''),status=?`
	args := []any{input.Name, input.AccountID, input.RegionID, input.AccessKeyID, input.RoleARN, input.RoleSessionName, input.Endpoint, input.DefaultInstanceType, input.DefaultImageID, input.DefaultVSwitchID, input.DefaultSecurityGroupID, statusOrActive(input.Status)}
	if strings.TrimSpace(input.AccessKeySecret) != "" {
		query += ",access_key_secret=?"
		args = append(args, input.AccessKeySecret)
	}
	if strings.TrimSpace(input.SecurityToken) != "" {
		query += ",security_token=?"
		args = append(args, input.SecurityToken)
	}
	query += " WHERE public_id=?"
	args = append(args, publicID)
	result, err := s.db.ExecContext(ctx, query, args...)
	if err != nil {
		if isDuplicate(err) {
			return domain.ErrConflict
		}
		return err
	}
	return s.updateOrNotFound(ctx, result, nil, "SELECT 1 FROM provider_accounts WHERE public_id=?", publicID)
}

func (s *Store) DeleteProviderAccount(ctx context.Context, publicID string) error {
	result, err := s.db.ExecContext(ctx, "UPDATE provider_accounts SET status='disabled' WHERE public_id=?", publicID)
	return s.updateOrNotFound(ctx, result, err, "SELECT 1 FROM provider_accounts WHERE public_id=?", publicID)
}

func (s *Store) ProviderAccountUsers(ctx context.Context, publicID string) ([]ProviderAccountUser, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT u.public_id,u.email,u.display_name,u.role,au.is_default,au.created_at
		FROM provider_account_users au JOIN provider_accounts a ON a.id=au.provider_account_id JOIN users u ON u.id=au.user_id
		WHERE a.public_id=? ORDER BY u.display_name`, publicID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]ProviderAccountUser, 0)
	for rows.Next() {
		var item ProviderAccountUser
		if err := rows.Scan(&item.UserID, &item.Email, &item.DisplayName, &item.Role, &item.IsDefault, &item.CreatedAt); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (s *Store) BindProviderAccountUser(ctx context.Context, accountPublicID, userPublicID string, isDefault bool) error {
	result, err := s.db.ExecContext(ctx, `INSERT INTO provider_account_users(provider_account_id,user_id,is_default)
		SELECT a.id,u.id,? FROM provider_accounts a CROSS JOIN users u WHERE a.public_id=? AND u.public_id=?
		ON DUPLICATE KEY UPDATE is_default=VALUES(is_default)`, isDefault, accountPublicID, userPublicID)
	if err != nil {
		if isDuplicate(err) {
			return domain.ErrConflict
		}
		return err
	}
	if rows, rowsErr := result.RowsAffected(); rowsErr != nil {
		return rowsErr
	} else if rows == 0 {
		var exists int
		if queryErr := s.db.QueryRowContext(ctx, `SELECT 1 FROM provider_accounts a CROSS JOIN users u
			WHERE a.public_id=? AND u.public_id=?`, accountPublicID, userPublicID).Scan(&exists); queryErr != nil {
			if queryErr == sql.ErrNoRows {
				return domain.ErrNotFound
			}
			return queryErr
		}
	}
	if isDefault {
		_, err = s.db.ExecContext(ctx, `UPDATE provider_account_users au JOIN provider_accounts a ON a.id=au.provider_account_id SET au.is_default=FALSE WHERE au.user_id=(SELECT id FROM users WHERE public_id=?) AND a.public_id<>?`, userPublicID, accountPublicID)
	}
	return err
}

func (s *Store) UnbindProviderAccountUser(ctx context.Context, accountPublicID, userPublicID string) error {
	result, err := s.db.ExecContext(ctx, `DELETE au FROM provider_account_users au JOIN provider_accounts a ON a.id=au.provider_account_id JOIN users u ON u.id=au.user_id WHERE a.public_id=? AND u.public_id=?`, accountPublicID, userPublicID)
	if err != nil {
		return err
	}
	if rows, rowsErr := result.RowsAffected(); rowsErr != nil {
		return rowsErr
	} else if rows > 0 {
		return nil
	}
	var exists int
	err = s.db.QueryRowContext(ctx, `SELECT 1 FROM provider_accounts a CROSS JOIN users u
		WHERE a.public_id=? AND u.public_id=?`, accountPublicID, userPublicID).Scan(&exists)
	if err == sql.ErrNoRows {
		return domain.ErrNotFound
	}
	return err
}

func (s *Store) AdminUsers(ctx context.Context) ([]domain.User, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,public_id,email,password_hash,display_name,role,status,created_at FROM users ORDER BY display_name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]domain.User, 0)
	for rows.Next() {
		item, err := scanUserRows(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (s *Store) UpdateAdminUser(ctx context.Context, publicID string, input AdminUserUpdate) error {
	query := "UPDATE users SET display_name=?,role=?,status=?"
	args := []any{input.DisplayName, input.Role, input.Status}
	if input.PasswordHash != "" {
		query += ",password_hash=?"
		args = append(args, input.PasswordHash)
	}
	query += " WHERE public_id=?"
	args = append(args, publicID)
	result, err := s.db.ExecContext(ctx, query, args...)
	if err != nil {
		return err
	}
	return s.updateOrNotFound(ctx, result, nil, "SELECT 1 FROM users WHERE public_id=?", publicID)
}

func (s *Store) DisableAdminUser(ctx context.Context, publicID string) error {
	result, err := s.db.ExecContext(ctx, "UPDATE users SET status='disabled' WHERE public_id=? AND role <> 'admin'", publicID)
	return s.updateOrNotFound(ctx, result, err, "SELECT 1 FROM users WHERE public_id=? AND role <> 'admin'", publicID)
}

func scanUserRows(row rowScanner) (domain.User, error) {
	var item domain.User
	err := row.Scan(&item.ID, &item.PublicID, &item.Email, &item.PasswordHash, &item.DisplayName, &item.Role, &item.Status, &item.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.User{}, domain.ErrNotFound
	}
	return item, err
}

func (s *Store) AdminProviderResources(ctx context.Context, resourceType string) ([]AdminProviderResource, error) {
	query := `SELECT pr.public_id,u.public_id,pr.resource_type,pr.provider_name,pr.provider_resource_id,COALESCE(pr.region_id,''),pr.status,COALESCE(a.public_id,''),COALESCE(a.name,'') FROM provider_resources pr JOIN users u ON u.id=pr.user_id LEFT JOIN provider_accounts a ON a.id=pr.provider_account_id`
	args := []any{}
	if resourceType != "" {
		query += " WHERE pr.resource_type=?"
		args = append(args, resourceType)
	}
	query += " ORDER BY pr.created_at DESC"
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]AdminProviderResource, 0)
	for rows.Next() {
		var item AdminProviderResource
		if err := rows.Scan(&item.PublicID, &item.UserID, &item.ResourceType, &item.ProviderName, &item.ProviderResourceID, &item.RegionID, &item.Status, &item.ProviderAccountID, &item.ProviderAccountName); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if resourceType == "" || resourceType == "instance" {
		instanceRows, err := s.db.QueryContext(ctx, `SELECT i.public_id,u.public_id,'instance',COALESCE(i.provider_name,'aliyun'),COALESCE(i.provider_resource_id,''),COALESCE(i.provider_region,''),i.status,COALESCE(a.public_id,''),COALESCE(a.name,'')
			FROM instances i JOIN users u ON u.id=i.user_id LEFT JOIN provider_accounts a ON a.id=i.provider_account_id WHERE i.deleted_at IS NULL ORDER BY i.created_at DESC`)
		if err != nil {
			return nil, err
		}
		defer instanceRows.Close()
		for instanceRows.Next() {
			var item AdminProviderResource
			if err := instanceRows.Scan(&item.PublicID, &item.UserID, &item.ResourceType, &item.ProviderName, &item.ProviderResourceID, &item.RegionID, &item.Status, &item.ProviderAccountID, &item.ProviderAccountName); err != nil {
				return nil, err
			}
			result = append(result, item)
		}
		if err := instanceRows.Err(); err != nil {
			return nil, err
		}
	}
	return result, nil
}

func (s *Store) AssociateProviderResource(ctx context.Context, resourceType, publicID, accountPublicID string) error {
	if strings.TrimSpace(accountPublicID) == "" {
		return domain.ErrInvalidInput
	}
	if resourceType == "instance" {
		result, err := s.db.ExecContext(ctx, `UPDATE instances i JOIN provider_accounts a ON a.public_id=? SET i.provider_account_id=a.id WHERE i.public_id=? AND i.deleted_at IS NULL`, accountPublicID, publicID)
		if err != nil {
			return err
		}
		if rows, _ := result.RowsAffected(); rows == 0 {
			return domain.ErrNotFound
		}
		return nil
	}
	result, err := s.db.ExecContext(ctx, `UPDATE provider_resources pr JOIN provider_accounts a ON a.public_id=? SET pr.provider_account_id=a.id WHERE pr.resource_type=? AND pr.public_id=?`, accountPublicID, resourceType, publicID)
	if err != nil {
		return err
	}
	if rows, _ := result.RowsAffected(); rows == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func statusOrActive(value string) string {
	if value == "disabled" {
		return value
	}
	return "active"
}

func randomPublicID() string { return time.Now().UTC().Format("20060102150405.000000") }
