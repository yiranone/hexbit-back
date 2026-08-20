package store

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"hexbit-back/internal/domain"
)

type Channel struct {
	ID            uint64    `json:"-"`
	PublicID      string    `json:"id"`
	Code          string    `json:"code"`
	Name          string    `json:"name"`
	Description   string    `json:"description"`
	Status        string    `json:"status"`
	UserCount     int       `json:"user_count"`
	ResourceCount int       `json:"resource_count"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type ChannelUser struct {
	UserID      string    `json:"user_id"`
	Email       string    `json:"email"`
	DisplayName string    `json:"display_name"`
	Role        string    `json:"role"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

type ChannelInput struct {
	Code        string
	Name        string
	Description string
	Status      string
}

const channelCountSQL = `
	(SELECT COUNT(*) FROM instances i JOIN users iu ON iu.id=i.user_id WHERE iu.channel_id=c.id AND i.deleted_at IS NULL) +
	(SELECT COUNT(*) FROM provider_resources pr JOIN users pu ON pu.id=pr.user_id WHERE pu.channel_id=c.id)`

func (s *Store) Channels(ctx context.Context) ([]Channel, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT c.id,c.public_id,c.code,c.name,c.description,c.status,
		(SELECT COUNT(*) FROM users u WHERE u.channel_id=c.id AND u.role IN ('member','viewer')),
		`+channelCountSQL+`,c.created_at,c.updated_at FROM channels c ORDER BY c.created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]Channel, 0)
	for rows.Next() {
		var item Channel
		if err := rows.Scan(&item.ID, &item.PublicID, &item.Code, &item.Name, &item.Description, &item.Status, &item.UserCount, &item.ResourceCount, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) CreateChannel(ctx context.Context, input ChannelInput, createdBy uint64) (Channel, error) {
	result, err := s.db.ExecContext(ctx, `INSERT INTO channels (public_id,code,name,description,status,created_by) VALUES (?,?,?,?,?,?)`,
		"chn_"+randomPublicID(), input.Code, input.Name, input.Description, channelStatus(input.Status), createdBy)
	if err != nil {
		if isDuplicate(err) {
			return Channel{}, domain.ErrConflict
		}
		return Channel{}, err
	}
	id, err := lastInsertID(result)
	if err != nil {
		return Channel{}, err
	}
	return s.channelByID(ctx, id)
}

func (s *Store) channelByID(ctx context.Context, id uint64) (Channel, error) {
	row := s.db.QueryRowContext(ctx, `SELECT c.id,c.public_id,c.code,c.name,c.description,c.status,
		(SELECT COUNT(*) FROM users u WHERE u.channel_id=c.id AND u.role IN ('member','viewer')),
		`+channelCountSQL+`,c.created_at,c.updated_at FROM channels c WHERE c.id=?`, id)
	var item Channel
	if err := row.Scan(&item.ID, &item.PublicID, &item.Code, &item.Name, &item.Description, &item.Status, &item.UserCount, &item.ResourceCount, &item.CreatedAt, &item.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return Channel{}, domain.ErrNotFound
		}
		return Channel{}, err
	}
	return item, nil
}

func (s *Store) UpdateChannel(ctx context.Context, publicID string, input ChannelInput) error {
	result, err := s.db.ExecContext(ctx, `UPDATE channels SET name=?,description=?,status=? WHERE public_id=?`, input.Name, input.Description, channelStatus(input.Status), publicID)
	if err != nil {
		return err
	}
	return s.updateOrNotFound(ctx, result, nil, "SELECT 1 FROM channels WHERE public_id=?", publicID)
}

func (s *Store) DeleteChannel(ctx context.Context, publicID string) error {
	var channelID uint64
	if err := s.db.QueryRowContext(ctx, "SELECT id FROM channels WHERE public_id=?", publicID).Scan(&channelID); err != nil {
		if err == sql.ErrNoRows {
			return domain.ErrNotFound
		}
		return err
	}
	var users int
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM users WHERE channel_id=? AND role IN ('member','viewer')", channelID).Scan(&users); err != nil {
		return err
	}
	if users > 0 {
		return domain.ErrConflict
	}
	result, err := s.db.ExecContext(ctx, "DELETE FROM channels WHERE id=?", channelID)
	return affectedOrNotFound(result, err)
}

func (s *Store) ChannelUsers(ctx context.Context, publicID string) ([]ChannelUser, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT u.public_id,u.email,u.display_name,u.role,u.status,u.created_at FROM users u JOIN channels c ON c.id=u.channel_id WHERE c.public_id=? ORDER BY u.created_at DESC`, publicID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]ChannelUser, 0)
	for rows.Next() {
		var item ChannelUser
		if err := rows.Scan(&item.UserID, &item.Email, &item.DisplayName, &item.Role, &item.Status, &item.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) AssignChannelUser(ctx context.Context, channelID, userID string) error {
	result, err := s.db.ExecContext(ctx, `UPDATE users u JOIN channels c ON c.public_id=? SET u.channel_id=c.id WHERE u.public_id=? AND u.role IN ('member','viewer')`, channelID, userID)
	if err != nil {
		return err
	}
	return s.updateOrNotFound(ctx, result, nil, `SELECT 1 FROM users u JOIN channels c ON c.id=u.channel_id
		WHERE c.public_id=? AND u.public_id=? AND u.role IN ('member','viewer')`, channelID, userID)
}

func (s *Store) UnassignChannelUser(ctx context.Context, channelID, userID string) error {
	result, err := s.db.ExecContext(ctx, `UPDATE users u JOIN channels c ON c.id=u.channel_id SET u.channel_id=NULL WHERE c.public_id=? AND u.public_id=?`, channelID, userID)
	if err != nil {
		return err
	}
	if affected, rowsErr := result.RowsAffected(); rowsErr != nil {
		return rowsErr
	} else if affected > 0 {
		return nil
	}
	// Unassigning an already-unassigned user is idempotent, but still reject
	// unknown channel or user IDs.
	var exists int
	err = s.db.QueryRowContext(ctx, `SELECT 1 FROM users u CROSS JOIN channels c
		WHERE c.public_id=? AND u.public_id=? AND u.role IN ('member','viewer')`, channelID, userID).Scan(&exists)
	if err == nil {
		return nil
	}
	if err == sql.ErrNoRows {
		return domain.ErrNotFound
	}
	return err
}

func channelStatus(status string) string {
	if strings.TrimSpace(status) == "disabled" {
		return "disabled"
	}
	return "active"
}
