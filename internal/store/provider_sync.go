package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
	"time"

	"hexbit-back/internal/domain"
)

type ProviderSyncJob struct {
	PublicID            string     `json:"id"`
	ProviderAccountID   string     `json:"provider_account_id"`
	ProviderAccountName string     `json:"provider_account_name"`
	Name                string     `json:"name"`
	Enabled             bool       `json:"enabled"`
	IntervalSeconds     int        `json:"interval_seconds"`
	ResourceTypes       []string   `json:"resource_types"`
	LastRunAt           *time.Time `json:"last_run_at,omitempty"`
	NextRunAt           *time.Time `json:"next_run_at,omitempty"`
	LastStatus          string     `json:"last_status"`
	LastError           string     `json:"last_error,omitempty"`
	LastSyncedCount     int        `json:"last_synced_count"`
	CreatedAt           time.Time  `json:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at"`
}

type ProviderSyncJobInput struct {
	ProviderAccountID string
	Name              string
	Enabled           bool
	IntervalSeconds   int
	ResourceTypes     []string
}

type ProviderSyncRun struct {
	PublicID     string     `json:"id"`
	JobID        string     `json:"job_id"`
	TriggerType  string     `json:"trigger_type"`
	Status       string     `json:"status"`
	StartedAt    *time.Time `json:"started_at,omitempty"`
	FinishedAt   *time.Time `json:"finished_at,omitempty"`
	SyncedCount  int        `json:"synced_count"`
	ErrorMessage string     `json:"error_message,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
}

type ProviderSyncResource struct {
	ProviderAccountID   string          `json:"provider_account_id"`
	ProviderAccountName string          `json:"provider_account_name"`
	ResourceType        string          `json:"resource_type"`
	ProviderResourceID  string          `json:"provider_resource_id"`
	RegionID            string          `json:"region_id"`
	Name                string          `json:"name"`
	Status              string          `json:"status"`
	Metadata            json.RawMessage `json:"metadata,omitempty"`
	FirstSeenAt         time.Time       `json:"first_seen_at"`
	LastSeenAt          time.Time       `json:"last_seen_at"`
}

func resourceTypesCSV(types []string) string {
	values := make([]string, 0, len(types))
	for _, value := range types {
		value = strings.TrimSpace(value)
		if value != "" {
			values = append(values, value)
		}
	}
	if len(values) == 0 {
		return "instance,vpc,subnet,eip,disk,security_group,mysql,redis"
	}
	return strings.Join(values, ",")
}

func parseResourceTypes(value string) []string {
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

func (s *Store) ProviderSyncJobs(ctx context.Context) ([]ProviderSyncJob, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT j.public_id,COALESCE(a.public_id,''),COALESCE(a.name,''),j.name,j.enabled,j.interval_seconds,j.resource_types,
		j.last_run_at,j.next_run_at,j.last_status,COALESCE(j.last_error,''),j.last_synced_count,j.created_at,j.updated_at
		FROM provider_sync_jobs j JOIN provider_accounts a ON a.id=j.provider_account_id ORDER BY j.created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]ProviderSyncJob, 0)
	for rows.Next() {
		item, err := scanProviderSyncJob(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func scanProviderSyncJob(row rowScanner) (ProviderSyncJob, error) {
	var item ProviderSyncJob
	var types string
	if err := row.Scan(&item.PublicID, &item.ProviderAccountID, &item.ProviderAccountName, &item.Name, &item.Enabled, &item.IntervalSeconds, &types,
		&item.LastRunAt, &item.NextRunAt, &item.LastStatus, &item.LastError, &item.LastSyncedCount, &item.CreatedAt, &item.UpdatedAt); err != nil {
		return item, err
	}
	item.ResourceTypes = parseResourceTypes(types)
	return item, nil
}

func (s *Store) CreateProviderSyncJob(ctx context.Context, input ProviderSyncJobInput, createdBy uint64) (ProviderSyncJob, error) {
	publicID := "sync_" + randomPublicID()
	interval := input.IntervalSeconds
	if interval < 60 {
		interval = 3600
	}
	next := time.Now().UTC().Add(time.Duration(interval) * time.Second)
	result, err := s.db.ExecContext(ctx, `INSERT INTO provider_sync_jobs(public_id,provider_account_id,name,enabled,interval_seconds,resource_types,next_run_at,created_by)
		SELECT ?,a.id,?,?,?,?,?,? FROM provider_accounts a WHERE a.public_id=? AND a.status='active'`, publicID, input.Name, input.Enabled, interval, resourceTypesCSV(input.ResourceTypes), next, createdBy, input.ProviderAccountID)
	if err != nil {
		if isDuplicate(err) {
			return ProviderSyncJob{}, domain.ErrConflict
		}
		return ProviderSyncJob{}, err
	}
	if rows, _ := result.RowsAffected(); rows == 0 {
		return ProviderSyncJob{}, domain.ErrNotFound
	}
	return s.providerSyncJobByPublicID(ctx, publicID)
}

func (s *Store) providerSyncJobByPublicID(ctx context.Context, publicID string) (ProviderSyncJob, error) {
	row := s.db.QueryRowContext(ctx, `SELECT j.public_id,COALESCE(a.public_id,''),COALESCE(a.name,''),j.name,j.enabled,j.interval_seconds,j.resource_types,
		j.last_run_at,j.next_run_at,j.last_status,COALESCE(j.last_error,''),j.last_synced_count,j.created_at,j.updated_at
		FROM provider_sync_jobs j JOIN provider_accounts a ON a.id=j.provider_account_id WHERE j.public_id=?`, publicID)
	item, err := scanProviderSyncJob(row)
	if errorsIsNoRows(err) {
		return ProviderSyncJob{}, domain.ErrNotFound
	}
	return item, err
}

func (s *Store) UpdateProviderSyncJob(ctx context.Context, publicID string, input ProviderSyncJobInput) error {
	current, err := s.providerSyncJobByPublicID(ctx, publicID)
	if err != nil {
		return err
	}
	// A sync job is owned by one provider account. Do not silently move it to
	// another account when a stale client submits an old job ID.
	if current.ProviderAccountID != input.ProviderAccountID {
		return domain.ErrNotFound
	}
	interval := input.IntervalSeconds
	if interval < 60 {
		interval = 3600
	}
	_, err = s.db.ExecContext(ctx, `UPDATE provider_sync_jobs j JOIN provider_accounts a ON a.public_id=? SET j.name=?,j.enabled=?,j.interval_seconds=?,j.resource_types=? WHERE j.public_id=?`, input.ProviderAccountID, input.Name, input.Enabled, interval, resourceTypesCSV(input.ResourceTypes), publicID)
	if err != nil {
		return err
	}
	// MySQL reports zero affected rows for an idempotent update. The existence
	// check above makes both changed and unchanged updates successful.
	return nil
}

func (s *Store) DisableProviderSyncJob(ctx context.Context, publicID string) error {
	result, err := s.db.ExecContext(ctx, "UPDATE provider_sync_jobs SET enabled=FALSE WHERE public_id=?", publicID)
	return s.updateOrNotFound(ctx, result, err, "SELECT 1 FROM provider_sync_jobs WHERE public_id=?", publicID)
}

func (s *Store) DueProviderSyncJobs(ctx context.Context, now time.Time) ([]ProviderSyncJob, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT j.public_id,COALESCE(a.public_id,''),COALESCE(a.name,''),j.name,j.enabled,j.interval_seconds,j.resource_types,
		j.last_run_at,j.next_run_at,j.last_status,COALESCE(j.last_error,''),j.last_synced_count,j.created_at,j.updated_at
		FROM provider_sync_jobs j JOIN provider_accounts a ON a.id=j.provider_account_id WHERE j.enabled=TRUE AND (j.next_run_at IS NULL OR j.next_run_at<=?)`, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]ProviderSyncJob, 0)
	for rows.Next() {
		item, err := scanProviderSyncJob(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (s *Store) CreateProviderSyncRun(ctx context.Context, jobPublicID, trigger string) (ProviderSyncRun, error) {
	publicID := "run_" + randomPublicID()
	result, err := s.db.ExecContext(ctx, `INSERT INTO provider_sync_runs(public_id,job_id,trigger_type)
		SELECT ?,id,? FROM provider_sync_jobs WHERE public_id=?`, publicID, trigger, jobPublicID)
	if err != nil {
		return ProviderSyncRun{}, err
	}
	if rows, _ := result.RowsAffected(); rows == 0 {
		return ProviderSyncRun{}, domain.ErrNotFound
	}
	return s.ProviderSyncRun(ctx, publicID)
}

func (s *Store) ProviderSyncRun(ctx context.Context, publicID string) (ProviderSyncRun, error) {
	var item ProviderSyncRun
	err := s.db.QueryRowContext(ctx, `SELECT r.public_id,j.public_id,r.trigger_type,r.status,r.started_at,r.finished_at,r.synced_count,COALESCE(r.error_message,''),r.created_at
		FROM provider_sync_runs r JOIN provider_sync_jobs j ON j.id=r.job_id WHERE r.public_id=?`, publicID).
		Scan(&item.PublicID, &item.JobID, &item.TriggerType, &item.Status, &item.StartedAt, &item.FinishedAt, &item.SyncedCount, &item.ErrorMessage, &item.CreatedAt)
	if errorsIsNoRows(err) {
		return ProviderSyncRun{}, domain.ErrNotFound
	}
	return item, err
}

func (s *Store) ProviderSyncRuns(ctx context.Context, jobPublicID string, limit int) ([]ProviderSyncRun, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	rows, err := s.db.QueryContext(ctx, `SELECT r.public_id,j.public_id,r.trigger_type,r.status,r.started_at,r.finished_at,r.synced_count,COALESCE(r.error_message,''),r.created_at
		FROM provider_sync_runs r JOIN provider_sync_jobs j ON j.id=r.job_id WHERE j.public_id=? ORDER BY r.created_at DESC LIMIT ?`, jobPublicID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]ProviderSyncRun, 0)
	for rows.Next() {
		var item ProviderSyncRun
		if err := rows.Scan(&item.PublicID, &item.JobID, &item.TriggerType, &item.Status, &item.StartedAt, &item.FinishedAt, &item.SyncedCount, &item.ErrorMessage, &item.CreatedAt); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (s *Store) StartProviderSyncRun(ctx context.Context, runPublicID string, started time.Time) error {
	_, err := s.db.ExecContext(ctx, "UPDATE provider_sync_runs SET status='running',started_at=? WHERE public_id=? AND status='queued'", started, runPublicID)
	return err
}

func (s *Store) FinishProviderSyncRun(ctx context.Context, runPublicID string, status string, count int, message string, finished time.Time) error {
	_, err := s.db.ExecContext(ctx, "UPDATE provider_sync_runs SET status=?,synced_count=?,error_message=NULLIF(?,''),finished_at=? WHERE public_id=?", status, count, message, finished, runPublicID)
	return err
}

func (s *Store) UpdateProviderSyncJobResult(ctx context.Context, runPublicID string, status string, count int, message string, lastRun, nextRun time.Time) error {
	_, err := s.db.ExecContext(ctx, `UPDATE provider_sync_jobs j JOIN provider_sync_runs r ON r.job_id=j.id SET j.last_run_at=?,j.next_run_at=?,j.last_status=?,j.last_error=NULLIF(?,''),j.last_synced_count=? WHERE r.public_id=?`, lastRun, nextRun, status, message, count, runPublicID)
	return err
}

func (s *Store) MarkProviderSyncQueued(ctx context.Context, jobPublicID string, nextRun time.Time) error {
	_, err := s.db.ExecContext(ctx, "UPDATE provider_sync_jobs SET last_status='queued',next_run_at=? WHERE public_id=? AND enabled=TRUE", nextRun, jobPublicID)
	return err
}

func (s *Store) UpsertProviderSyncResource(ctx context.Context, accountPublicID, resourceType, providerID, regionID, name, status string, metadata any, seenAt time.Time) error {
	encoded, err := json.Marshal(metadata)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO provider_sync_resources(provider_account_id,resource_type,provider_resource_id,region_id,name,status,metadata,last_seen_at)
		SELECT a.id,?,?,?,?,?,?,? FROM provider_accounts a WHERE a.public_id=?
		ON DUPLICATE KEY UPDATE region_id=VALUES(region_id),name=VALUES(name),status=VALUES(status),metadata=VALUES(metadata),last_seen_at=VALUES(last_seen_at)`, resourceType, providerID, regionID, name, status, encoded, seenAt, accountPublicID)
	return err
}

func (s *Store) MarkProviderSyncResourcesStale(ctx context.Context, accountPublicID string, resourceTypes []string, seenBefore time.Time) error {
	query := `UPDATE provider_sync_resources r JOIN provider_accounts a ON a.id=r.provider_account_id SET r.status='deleted' WHERE a.public_id=? AND r.last_seen_at<?`
	args := []any{accountPublicID, seenBefore}
	validTypes := make([]string, 0, len(resourceTypes))
	for _, resourceType := range resourceTypes {
		if strings.TrimSpace(resourceType) != "" {
			validTypes = append(validTypes, resourceType)
		}
	}
	if len(validTypes) > 0 {
		placeholders := make([]string, len(validTypes))
		for index, resourceType := range validTypes {
			placeholders[index] = "?"
			args = append(args, resourceType)
		}
		query += " AND r.resource_type IN (" + strings.Join(placeholders, ",") + ")"
	}
	if _, err := s.db.ExecContext(ctx, query, args...); err != nil {
		return err
	}
	if hasResourceType(resourceTypes, "instance") {
		_, err := s.db.ExecContext(ctx, `UPDATE instances i JOIN provider_accounts a ON a.id=i.provider_account_id
			SET i.status='deleted',i.deleted_at=NOW(6),i.provider_status='deleted',i.last_synced_at=NOW(6)
			WHERE a.public_id=? AND i.provider_name='aliyun' AND i.provider_resource_id IN
				(SELECT r.provider_resource_id FROM provider_sync_resources r WHERE r.provider_account_id=a.id AND r.resource_type='instance' AND r.status='deleted')`, accountPublicID)
		return err
	}
	return nil
}

func hasResourceType(types []string, value string) bool {
	for _, item := range types {
		if item == value {
			return true
		}
	}
	return false
}

func (s *Store) AdminProviderSyncResources(ctx context.Context, accountPublicID, resourceType string) ([]ProviderSyncResource, error) {
	query := `SELECT a.public_id,a.name,r.resource_type,r.provider_resource_id,COALESCE(r.region_id,''),COALESCE(r.name,''),r.status,COALESCE(r.metadata,JSON_OBJECT()),r.first_seen_at,r.last_seen_at FROM provider_sync_resources r JOIN provider_accounts a ON a.id=r.provider_account_id WHERE 1=1`
	args := make([]any, 0, 2)
	if accountPublicID != "" {
		query += " AND a.public_id=?"
		args = append(args, accountPublicID)
	}
	if resourceType != "" {
		query += " AND r.resource_type=?"
		args = append(args, resourceType)
	}
	query += " ORDER BY r.last_seen_at DESC"
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]ProviderSyncResource, 0)
	for rows.Next() {
		var item ProviderSyncResource
		if err := rows.Scan(&item.ProviderAccountID, &item.ProviderAccountName, &item.ResourceType, &item.ProviderResourceID, &item.RegionID, &item.Name, &item.Status, &item.Metadata, &item.FirstSeenAt, &item.LastSeenAt); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func errorsIsNoRows(err error) bool { return err == sql.ErrNoRows }
