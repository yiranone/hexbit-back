package store

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"hexbit-back/internal/domain"
)

type AliyunRegion struct {
	ID        uint64    `json:"-"`
	PublicID  string    `json:"id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	Status    string    `json:"status"`
	ZoneCount int       `json:"zone_count"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type AliyunZone struct {
	ID         uint64    `json:"-"`
	PublicID   string    `json:"id"`
	RegionID   string    `json:"region_id"`
	RegionCode string    `json:"region_code"`
	RegionName string    `json:"region_name"`
	ZoneCode   string    `json:"zone_code"`
	Name       string    `json:"name"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type AliyunRegionInput struct {
	Code   string
	Name   string
	Status string
}
type AliyunZoneInput struct {
	RegionID string
	ZoneCode string
	Name     string
	Status   string
}

func (s *Store) AliyunRegions(ctx context.Context) ([]AliyunRegion, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT r.id,r.public_id,r.code,r.name,r.status,
		(SELECT COUNT(*) FROM aliyun_zones z WHERE z.region_id=r.id AND z.status='active'),r.created_at,r.updated_at
		FROM aliyun_regions r ORDER BY r.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]AliyunRegion, 0)
	for rows.Next() {
		var item AliyunRegion
		if err := rows.Scan(&item.ID, &item.PublicID, &item.Code, &item.Name, &item.Status, &item.ZoneCount, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (s *Store) ActiveAliyunRegion(ctx context.Context, code string) (bool, error) {
	var exists bool
	err := s.db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM aliyun_regions WHERE code=? AND status='active')", strings.TrimSpace(code)).Scan(&exists)
	return exists, err
}

func (s *Store) CreateAliyunRegion(ctx context.Context, input AliyunRegionInput, createdBy uint64) (AliyunRegion, error) {
	result, err := s.db.ExecContext(ctx, `INSERT INTO aliyun_regions(public_id,code,name,status,created_by) VALUES(?,?,?,?,?)`, "areg_"+randomPublicID(), input.Code, input.Name, catalogStatus(input.Status), createdBy)
	if err != nil {
		if isDuplicate(err) {
			return AliyunRegion{}, domain.ErrConflict
		}
		return AliyunRegion{}, err
	}
	id, err := lastInsertID(result)
	if err != nil {
		return AliyunRegion{}, err
	}
	return s.aliyunRegionByID(ctx, id)
}

func (s *Store) aliyunRegionByID(ctx context.Context, id uint64) (AliyunRegion, error) {
	row := s.db.QueryRowContext(ctx, `SELECT r.id,r.public_id,r.code,r.name,r.status,(SELECT COUNT(*) FROM aliyun_zones z WHERE z.region_id=r.id AND z.status='active'),r.created_at,r.updated_at FROM aliyun_regions r WHERE r.id=?`, id)
	var item AliyunRegion
	if err := row.Scan(&item.ID, &item.PublicID, &item.Code, &item.Name, &item.Status, &item.ZoneCount, &item.CreatedAt, &item.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return AliyunRegion{}, domain.ErrNotFound
		}
		return AliyunRegion{}, err
	}
	return item, nil
}

func (s *Store) UpdateAliyunRegion(ctx context.Context, publicID string, input AliyunRegionInput) error {
	result, err := s.db.ExecContext(ctx, "UPDATE aliyun_regions SET code=?,name=?,status=? WHERE public_id=?", input.Code, input.Name, catalogStatus(input.Status), publicID)
	if err != nil {
		if isDuplicate(err) {
			return domain.ErrConflict
		}
		return err
	}
	return s.updateOrNotFound(ctx, result, nil, "SELECT 1 FROM aliyun_regions WHERE public_id=?", publicID)
}

func (s *Store) DisableAliyunRegion(ctx context.Context, publicID string) error {
	result, err := s.db.ExecContext(ctx, "UPDATE aliyun_regions SET status='disabled' WHERE public_id=?", publicID)
	return s.updateOrNotFound(ctx, result, err, "SELECT 1 FROM aliyun_regions WHERE public_id=?", publicID)
}

func (s *Store) AliyunZones(ctx context.Context, regionID string) ([]AliyunZone, error) {
	query := `SELECT z.id,z.public_id,r.public_id,r.code,r.name,z.zone_code,z.name,z.status,z.created_at,z.updated_at FROM aliyun_zones z JOIN aliyun_regions r ON r.id=z.region_id`
	args := []any{}
	if strings.TrimSpace(regionID) != "" {
		query += " WHERE r.public_id=?"
		args = append(args, regionID)
	}
	query += " ORDER BY r.name,z.zone_code"
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]AliyunZone, 0)
	for rows.Next() {
		var item AliyunZone
		if err := rows.Scan(&item.ID, &item.PublicID, &item.RegionID, &item.RegionCode, &item.RegionName, &item.ZoneCode, &item.Name, &item.Status, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (s *Store) CreateAliyunZone(ctx context.Context, input AliyunZoneInput, createdBy uint64) (AliyunZone, error) {
	result, err := s.db.ExecContext(ctx, `INSERT INTO aliyun_zones(public_id,region_id,zone_code,name,status,created_by) SELECT ?,id,?,?,?,? FROM aliyun_regions WHERE public_id=?`, "azone_"+randomPublicID(), input.ZoneCode, input.Name, catalogStatus(input.Status), createdBy, input.RegionID)
	if err != nil {
		if isDuplicate(err) {
			return AliyunZone{}, domain.ErrConflict
		}
		return AliyunZone{}, err
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return AliyunZone{}, domain.ErrNotFound
	}
	id, err := lastInsertID(result)
	if err != nil {
		return AliyunZone{}, err
	}
	return s.aliyunZoneByID(ctx, id)
}

func (s *Store) aliyunZoneByID(ctx context.Context, id uint64) (AliyunZone, error) {
	row := s.db.QueryRowContext(ctx, `SELECT z.id,z.public_id,r.public_id,r.code,r.name,z.zone_code,z.name,z.status,z.created_at,z.updated_at FROM aliyun_zones z JOIN aliyun_regions r ON r.id=z.region_id WHERE z.id=?`, id)
	var item AliyunZone
	if err := row.Scan(&item.ID, &item.PublicID, &item.RegionID, &item.RegionCode, &item.RegionName, &item.ZoneCode, &item.Name, &item.Status, &item.CreatedAt, &item.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return AliyunZone{}, domain.ErrNotFound
		}
		return AliyunZone{}, err
	}
	return item, nil
}

func (s *Store) UpdateAliyunZone(ctx context.Context, publicID string, input AliyunZoneInput) error {
	result, err := s.db.ExecContext(ctx, `UPDATE aliyun_zones z JOIN aliyun_regions r ON r.public_id=? SET z.region_id=r.id,z.zone_code=?,z.name=?,z.status=? WHERE z.public_id=?`, input.RegionID, input.ZoneCode, input.Name, catalogStatus(input.Status), publicID)
	if err != nil {
		if isDuplicate(err) {
			return domain.ErrConflict
		}
		return err
	}
	return s.updateOrNotFound(ctx, result, nil, "SELECT 1 FROM aliyun_zones WHERE public_id=?", publicID)
}

func (s *Store) DisableAliyunZone(ctx context.Context, publicID string) error {
	result, err := s.db.ExecContext(ctx, "UPDATE aliyun_zones SET status='disabled' WHERE public_id=?", publicID)
	return s.updateOrNotFound(ctx, result, err, "SELECT 1 FROM aliyun_zones WHERE public_id=?", publicID)
}

func catalogStatus(value string) string {
	if value == "disabled" {
		return value
	}
	return "active"
}
