package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"
)

// MaterializeProviderSyncInstances makes the provider inventory usable by the
// normal tenant instance APIs. The provider resource table remains the raw
// reconciliation snapshot; this table is the customer-facing projection.
func (s *Store) MaterializeProviderSyncInstances(ctx context.Context, accountPublicID string) error {
	query := `SELECT a.id,COALESCE((SELECT au.user_id FROM provider_account_users au WHERE au.provider_account_id=a.id ORDER BY au.is_default DESC,au.created_at LIMIT 1),a.created_by,(SELECT id FROM users WHERE role='admin' ORDER BY id LIMIT 1)),
		r.provider_resource_id,COALESCE(r.region_id,''),COALESCE(r.name,''),r.status,COALESCE(r.metadata,JSON_OBJECT())
		FROM provider_sync_resources r JOIN provider_accounts a ON a.id=r.provider_account_id
		WHERE r.resource_type='instance' AND r.status <> 'deleted'`
	args := []any{}
	if strings.TrimSpace(accountPublicID) != "" {
		query += " AND a.public_id=?"
		args = append(args, strings.TrimSpace(accountPublicID))
	}
	query += " ORDER BY r.last_seen_at DESC"
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for rows.Next() {
		var accountID, userID sql.NullInt64
		var providerID, regionID, name, status string
		var metadata []byte
		if err := rows.Scan(&accountID, &userID, &providerID, &regionID, &name, &status, &metadata); err != nil {
			return err
		}
		if !accountID.Valid || !userID.Valid || strings.TrimSpace(providerID) == "" {
			continue
		}
		if err := upsertSyncedInstance(ctx, tx, uint64(accountID.Int64), uint64(userID.Int64), providerID, regionID, name, status, metadata); err != nil {
			return err
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	return tx.Commit()
}

func upsertSyncedInstance(ctx context.Context, tx *sql.Tx, accountID, userID uint64, providerID, regionID, name, providerStatus string, rawMetadata []byte) error {
	metadata := map[string]any{}
	if len(rawMetadata) > 0 {
		_ = json.Unmarshal(rawMetadata, &metadata)
	}
	if name == "" {
		name = metadataString(metadata, "name")
	}
	if name == "" {
		name = providerID
	}
	regionID = strings.TrimSpace(regionID)
	if regionID == "" {
		regionID = metadataString(metadata, "region_id")
	}
	if regionID == "" {
		regionID = "aliyun-unknown"
	}
	zone := metadataString(metadata, "zone_id")
	if zone == "" {
		zone = metadataString(metadata, "zone")
	}
	if zone == "" {
		zone = "synced"
	}

	regionDBID, err := ensureSyncedRegion(ctx, tx, regionID)
	if err != nil {
		return err
	}
	offeringID, err := ensureSyncedOffering(ctx, tx, providerID, name, regionDBID, zone, metadata)
	if err != nil {
		return err
	}

	status := normalizeSyncedInstanceStatus(providerStatus)
	billingMode := "hourly"
	chargeType := strings.ToLower(metadataString(metadata, "charge_type"))
	if strings.Contains(chargeType, "prepaid") || strings.Contains(chargeType, "monthly") {
		billingMode = "monthly"
	}
	image := metadataString(metadata, "os_name")
	if image == "" {
		image = metadataString(metadata, "image_id")
	}
	if image == "" {
		image = "阿里云同步实例"
	}
	vpc := metadataString(metadata, "vpc_id")
	if vpc == "" {
		vpc = "default"
	}
	publicIP := nullIfEmpty(metadataString(metadata, "public_ip"))
	privateIP := nullIfEmpty(metadataString(metadata, "private_ip"))
	autoRenew := metadataBool(metadata, "auto_renew_enabled")
	expiresAt := parseSyncedTime(metadataString(metadata, "expired_time"))
	providerMetadata := rawMetadata
	if len(providerMetadata) == 0 {
		providerMetadata = []byte(`{}`)
	}

	var instanceID uint64
	err = tx.QueryRowContext(ctx, `SELECT id FROM instances WHERE provider_name='aliyun' AND provider_resource_id=? LIMIT 1`, providerID).Scan(&instanceID)
	if err == nil {
		_, err = tx.ExecContext(ctx, `UPDATE instances SET name=?,status=?,billing_mode=?,duration_months=?,auto_renew=?,image=?,vpc=?,public_ip=?,private_ip=?,provider_account_id=?,provider_region=?,provider_status=?,provider_metadata=?,last_synced_at=NOW(6),expires_at=?,deleted_at=NULL,started_at=IF(?='running',COALESCE(started_at,NOW(6)),started_at) WHERE id=?`,
			name, status, billingMode, nullableDuration(billingMode), autoRenew, image, vpc, publicIP, privateIP, accountID, regionID, providerStatus, providerMetadata, expiresAt, status, instanceID)
		return err
	}
	if err != sql.ErrNoRows {
		return err
	}
	publicID := syncedInstancePublicID(providerID)
	result, err := tx.ExecContext(ctx, `INSERT INTO instances
		(public_id,user_id,offering_id,name,status,billing_mode,duration_months,auto_renew,image,vpc,public_ip,private_ip,provider_name,provider_account_id,provider_resource_id,provider_region,provider_status,provider_metadata,last_synced_at,expires_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,NOW(6),?)`,
		publicID, userID, offeringID, name, status, billingMode, nullableDuration(billingMode), autoRenew, image, vpc, publicIP, privateIP, "aliyun", accountID, providerID, regionID, providerStatus, providerMetadata, expiresAt)
	if err != nil {
		return err
	}
	instanceID, err = lastInsertID(result)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO instance_events(instance_id,actor_user_id,action,to_status,detail) VALUES(?,?, 'sync', ?, JSON_OBJECT('provider_resource_id',?))`, instanceID, userID, status, providerID)
	return err
}

func ensureSyncedRegion(ctx context.Context, tx *sql.Tx, code string) (uint64, error) {
	var id uint64
	err := tx.QueryRowContext(ctx, "SELECT id FROM regions WHERE code=?", code).Scan(&id)
	if err == nil {
		return id, nil
	}
	if err != sql.ErrNoRows {
		return 0, err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO regions(code,name,country,status) VALUES(?,?,?,'active')`, code, code, "阿里云"); err != nil && !isDuplicate(err) {
		return 0, err
	}
	err = tx.QueryRowContext(ctx, "SELECT id FROM regions WHERE code=?", code).Scan(&id)
	return id, err
}

func ensureSyncedOffering(ctx context.Context, tx *sql.Tx, providerID, name string, regionID uint64, zone string, metadata map[string]any) (uint64, error) {
	hash := sha256.Sum256([]byte("aliyun-sync:" + providerID))
	code := fmt.Sprintf("sync-%x", hash[:16])
	var id uint64
	err := tx.QueryRowContext(ctx, "SELECT id FROM offerings WHERE code=? AND region_id=? AND zone=?", code, regionID, zone).Scan(&id)
	if err == nil {
		return id, nil
	}
	if err != sql.ErrNoRows {
		return 0, err
	}
	vcpu := uint(maxFloat(metadataNumber(metadata, "vcpu"), 0))
	memory := uint(math.Ceil(maxFloat(metadataNumber(metadata, "memory_gib"), metadataNumber(metadata, "memory_mib")/1024)))
	if memory == 0 {
		memory = 1
	}
	disk := uint(maxFloat(metadataNumber(metadata, "disk_gib"), 0))
	network := uint(maxFloat(metadataNumber(metadata, "public_bandwidth_in_mbps"), 0))
	category := "cpu"
	gpuCount := uint(maxFloat(metadataNumber(metadata, "gpu_amount"), 0))
	gpuSpec := nullIfEmpty(metadataString(metadata, "gpu_spec"))
	if gpuCount > 0 {
		category = "gpu"
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO offerings(code,name,category,region_id,zone,cpu_model,vcpu,memory_gib,gpu_model,gpu_count,gpu_memory_gib,disk_gib,network_mbps,price_hourly,price_monthly,currency,stock,status)
		VALUES(?,?,?,?,?,?,?,?,?,?,0,?,?,0,0,'USDT',0,'disabled')`, code, "阿里云同步 · "+name, category, regionID, zone, metadataString(metadata, "instance_type"), vcpu, memory, gpuSpec, gpuCount, disk, network)
	if err != nil && !isDuplicate(err) {
		return 0, err
	}
	err = tx.QueryRowContext(ctx, "SELECT id FROM offerings WHERE code=? AND region_id=? AND zone=?", code, regionID, zone).Scan(&id)
	return id, err
}

func syncedInstancePublicID(providerID string) string {
	hash := sha256.Sum256([]byte("instance:" + providerID))
	return fmt.Sprintf("ins_sync_%x", hash[:16])
}

func normalizeSyncedInstanceStatus(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "running", "run":
		return "running"
	case "stopped", "stop":
		return "stopped"
	case "starting", "stopping", "creating", "pending":
		return "provisioning"
	case "error", "failed":
		return "error"
	default:
		return "stopped"
	}
}

func nullableDuration(billingMode string) any {
	if billingMode == "monthly" {
		return 1
	}
	return nil
}

func metadataString(metadata map[string]any, key string) string {
	value, ok := metadata[key]
	if !ok || value == nil {
		return ""
	}
	return strings.TrimSpace(fmt.Sprint(value))
}

func metadataNumber(metadata map[string]any, key string) float64 {
	value, ok := metadata[key]
	if !ok || value == nil {
		return 0
	}
	switch number := value.(type) {
	case float64:
		return number
	case json.Number:
		parsed, _ := number.Float64()
		return parsed
	default:
		var parsed float64
		_, _ = fmt.Sscan(fmt.Sprint(value), &parsed)
		return parsed
	}
}

func metadataBool(metadata map[string]any, key string) bool {
	value, ok := metadata[key]
	if !ok {
		return false
	}
	boolean, ok := value.(bool)
	return ok && boolean
}

func maxFloat(value, fallback float64) float64 {
	if value > 0 {
		return value
	}
	return fallback
}

func parseSyncedTime(value string) any {
	if value == "" {
		return nil
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return nil
	}
	return parsed
}
