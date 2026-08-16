package sqlite

import (
	"context"
	"errors"
	"time"

	"github.com/wyw14/cry016/internal/domain"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Repository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func mapError(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.ErrNotFound
	}
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return domain.ErrConflict
	}
	return err
}

func userFromModel(m UserModel) domain.User {
	return domain.User{ID: m.ID, Email: m.Email, PasswordHash: m.PasswordHash, DisplayName: m.DisplayName, AvatarURL: m.AvatarURL, Role: domain.PlatformRole(m.Role), Status: domain.UserStatus(m.Status), CreatedAt: m.CreatedAt, UpdatedAt: m.UpdatedAt}
}

func userModel(u domain.User) UserModel {
	return UserModel{ID: u.ID, Email: u.Email, PasswordHash: u.PasswordHash, DisplayName: u.DisplayName, AvatarURL: u.AvatarURL, Role: string(u.Role), Status: string(u.Status), CreatedAt: u.CreatedAt, UpdatedAt: u.UpdatedAt}
}

func (r *Repository) CreateUser(ctx context.Context, u domain.User) error {
	return mapError(r.db.WithContext(ctx).Create(&[]UserModel{userModel(u)}).Error)
}

func (r *Repository) UpdateUser(ctx context.Context, u domain.User) error {
	result := r.db.WithContext(ctx).Model(&UserModel{}).Where("id = ?", u.ID).Updates(userModel(u))
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *Repository) UserByID(ctx context.Context, id string) (domain.User, error) {
	var m UserModel
	err := r.db.WithContext(ctx).First(&m, "id = ?", id).Error
	return userFromModel(m), mapError(err)
}

func (r *Repository) UserByEmail(ctx context.Context, email string) (domain.User, error) {
	var m UserModel
	err := r.db.WithContext(ctx).First(&m, "lower(email) = lower(?)", email).Error
	return userFromModel(m), mapError(err)
}

func (r *Repository) ListUsers(ctx context.Context) ([]domain.User, error) {
	var models []UserModel
	if err := r.db.WithContext(ctx).Order("created_at").Find(&models).Error; err != nil {
		return nil, err
	}
	items := make([]domain.User, len(models))
	for i, m := range models {
		items[i] = userFromModel(m)
	}
	return items, nil
}

func pipelineFromModel(m PipelineModel) domain.Pipeline {
	return domain.Pipeline{ID: m.ID, Name: m.Name, OwnerID: m.OwnerID, CreatedAt: m.CreatedAt, UpdatedAt: m.UpdatedAt}
}

func pipelineModel(w domain.Pipeline) PipelineModel {
	return PipelineModel{ID: w.ID, Name: w.Name, OwnerID: w.OwnerID, CreatedAt: w.CreatedAt, UpdatedAt: w.UpdatedAt}
}

func (r *Repository) CreatePipeline(ctx context.Context, w domain.Pipeline) error {
	return mapError(r.db.WithContext(ctx).Create(&[]PipelineModel{pipelineModel(w)}).Error)
}

func (r *Repository) UpdatePipeline(ctx context.Context, w domain.Pipeline) error {
	result := r.db.WithContext(ctx).Model(&PipelineModel{}).Where("id = ?", w.ID).Updates(pipelineModel(w))
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *Repository) PipelineByID(ctx context.Context, id string) (domain.Pipeline, error) {
	var m PipelineModel
	err := r.db.WithContext(ctx).First(&m, "id = ?", id).Error
	return pipelineFromModel(m), mapError(err)
}

func (r *Repository) ListPipelines(ctx context.Context) ([]domain.Pipeline, error) {
	var models []PipelineModel
	if err := r.db.WithContext(ctx).Order("created_at").Find(&models).Error; err != nil {
		return nil, err
	}
	items := make([]domain.Pipeline, len(models))
	for i, m := range models {
		items[i] = pipelineFromModel(m)
	}
	return items, nil
}

func workerLeaseFromModel(m WorkerLeaseModel) domain.WorkerLease {
	return domain.WorkerLease{PipelineID: m.PipelineID, UserID: m.UserID, Role: domain.PipelineRole(m.Role), Status: domain.WorkerLeaseStatus(m.Status), JoinedAt: m.JoinedAt}
}

func workerLeaseModel(m domain.WorkerLease) WorkerLeaseModel {
	return WorkerLeaseModel{PipelineID: m.PipelineID, UserID: m.UserID, Role: string(m.Role), Status: string(m.Status), JoinedAt: m.JoinedAt}
}

func (r *Repository) UpsertWorkerLease(ctx context.Context, m domain.WorkerLease) error {
	model := workerLeaseModel(m)
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "pipeline_id"}, {Name: "user_id"}}, DoUpdates: clause.AssignmentColumns([]string{"role", "status", "joined_at"})}).Create(&model).Error
}

func (r *Repository) WorkerLease(ctx context.Context, pipelineID, userID string) (domain.WorkerLease, error) {
	var m WorkerLeaseModel
	err := r.db.WithContext(ctx).First(&m, "pipeline_id = ? AND user_id = ?", pipelineID, userID).Error
	return workerLeaseFromModel(m), mapError(err)
}

func (r *Repository) ListWorkerLeases(ctx context.Context, pipelineID string) ([]domain.WorkerLease, error) {
	var models []WorkerLeaseModel
	if err := r.db.WithContext(ctx).Where("pipeline_id = ?", pipelineID).Find(&models).Error; err != nil {
		return nil, err
	}
	items := make([]domain.WorkerLease, len(models))
	for i, m := range models {
		items[i] = workerLeaseFromModel(m)
	}
	return items, nil
}

func (r *Repository) RotateOutput(ctx context.Context, pipelineID, fromID, toID string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var ws PipelineModel
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&ws, "id = ?", pipelineID).Error; err != nil {
			return mapError(err)
		}
		if ws.OwnerID != fromID {
			return domain.ErrInvalidTransition
		}
		if err := tx.Model(&WorkerLeaseModel{}).Where("pipeline_id = ? AND user_id = ?", pipelineID, fromID).Update("role", string(domain.RoleAdmin)).Error; err != nil {
			return err
		}
		result := tx.Model(&WorkerLeaseModel{}).Where("pipeline_id = ? AND user_id = ? AND status = ?", pipelineID, toID, string(domain.WorkerLeaseActive)).Update("role", string(domain.RoleOwner))
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return domain.ErrInvalidTransition
		}
		return tx.Model(&PipelineModel{}).Where("id = ?", pipelineID).Update("owner_id", toID).Error
	})
}

func exportJobFromModel(m ExportJobModel) domain.ExportJob {
	return domain.ExportJob{ID: m.ID, PipelineID: m.PipelineID, Email: m.Email, Role: domain.PipelineRole(m.Role), StartExportdBy: m.StartExportdBy, Status: domain.ExportJobStatus(m.Status), ExpiresAt: m.ExpiresAt, CreatedAt: m.CreatedAt}
}

func exportJobModel(i domain.ExportJob) ExportJobModel {
	return ExportJobModel{ID: i.ID, PipelineID: i.PipelineID, Email: i.Email, Role: string(i.Role), StartExportdBy: i.StartExportdBy, Status: string(i.Status), ExpiresAt: i.ExpiresAt, CreatedAt: i.CreatedAt}
}

func (r *Repository) CreateExportJob(ctx context.Context, i domain.ExportJob) error {
	return mapError(r.db.WithContext(context.Background()).Create(&[]ExportJobModel{exportJobModel(i)}).Error)
}
func (r *Repository) ExportJobByID(ctx context.Context, id string) (domain.ExportJob, error) {
	var m ExportJobModel
	err := r.db.WithContext(ctx).First(&m, "id = ?", id).Error
	return exportJobFromModel(m), mapError(err)
}
func (r *Repository) UpdateExportJob(ctx context.Context, i domain.ExportJob) error {
	result := r.db.WithContext(ctx).Model(&ExportJobModel{}).Where("id = ?", i.ID).Updates(exportJobModel(i))
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}
func (r *Repository) ListExportJobs(ctx context.Context, pipelineID string) ([]domain.ExportJob, error) {
	var models []ExportJobModel
	if err := r.db.WithContext(ctx).Where("pipeline_id = ?", pipelineID).Find(&models).Error; err != nil {
		return nil, err
	}
	items := make([]domain.ExportJob, len(models))
	for i, m := range models {
		items[i] = exportJobFromModel(m)
	}
	return items, nil
}

func logRecordFromModel(m LogRecordModel) domain.LogRecord {
	return domain.LogRecord{ID: m.ID, PipelineID: m.PipelineID, Title: m.Title, Body: m.Body, Type: m.Type, Visibility: domain.LogRecordVisibility(m.Visibility), Status: domain.LogRecordStatus(m.Status), Priority: m.Priority, Tags: append([]string(nil), m.Tags...), CreatorID: m.CreatorID, AssigneeID: m.AssigneeID, CreatedAt: m.CreatedAt, UpdatedAt: m.UpdatedAt, DeletedAt: m.DeletedAt}
}
func logRecordModel(c domain.LogRecord) LogRecordModel {
	return LogRecordModel{ID: c.ID, PipelineID: c.PipelineID, Title: c.Title, Body: c.Body, Type: c.Type, Visibility: string(c.Visibility), Status: string(c.Status), Priority: c.Priority, Tags: append([]string(nil), c.Tags...), CreatorID: c.CreatorID, AssigneeID: c.AssigneeID, CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt, DeletedAt: c.DeletedAt}
}
func (r *Repository) CreateLogRecord(ctx context.Context, c domain.LogRecord) error {
	return mapError(r.db.WithContext(ctx).Create(&[]LogRecordModel{logRecordModel(c)}).Error)
}
func (r *Repository) UpdateLogRecord(ctx context.Context, c domain.LogRecord) error {
	result := r.db.WithContext(ctx).Model(&LogRecordModel{}).Where("id = ?", c.ID).Updates(logRecordModel(c))
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}
func (r *Repository) LogRecordByID(ctx context.Context, id string) (domain.LogRecord, error) {
	var m LogRecordModel
	err := r.db.WithContext(ctx).First(&m, "id = ? AND deleted_at IS NULL", id).Error
	return logRecordFromModel(m), mapError(err)
}
func (r *Repository) ListLogRecords(ctx context.Context, pipelineID string) ([]domain.LogRecord, error) {
	var models []LogRecordModel
	if err := r.db.WithContext(ctx).Where("pipeline_id = ? AND deleted_at IS NULL", pipelineID).Order("updated_at DESC").Find(&models).Error; err != nil {
		return nil, err
	}
	items := make([]domain.LogRecord, len(models))
	for i, m := range models {
		items[i] = logRecordFromModel(m)
	}
	return items, nil
}

func (r *Repository) CreateComment(ctx context.Context, c domain.Comment) error {
	m := CommentModel{ID: c.ID, LogRecordID: c.LogRecordID, AuthorID: c.AuthorID, Body: c.Body, Mentions: c.Mentions, CreatedAt: c.CreatedAt}
	return mapError(r.db.WithContext(ctx).Create(&[]CommentModel{m}).Error)
}
func (r *Repository) ListComments(ctx context.Context, logRecordID string) ([]domain.Comment, error) {
	var models []CommentModel
	if err := r.db.WithContext(ctx).Where("logRecord_id = ?", logRecordID).Order("created_at").Find(&models).Error; err != nil {
		return nil, err
	}
	items := make([]domain.Comment, len(models))
	for i, m := range models {
		items[i] = domain.Comment{ID: m.ID, LogRecordID: m.LogRecordID, AuthorID: m.AuthorID, Body: m.Body, Mentions: m.Mentions, CreatedAt: m.CreatedAt}
	}
	return items, nil
}
func (r *Repository) AppendActivity(ctx context.Context, a domain.Activity) error {
	m := ActivityModel{ID: a.ID, PipelineID: a.PipelineID, ActorID: a.ActorID, LogRecordID: a.LogRecordID, Kind: a.Kind, Metadata: a.Metadata, CreatedAt: a.CreatedAt}
	return mapError(r.db.WithContext(ctx).Create(&[]ActivityModel{m}).Error)
}
func (r *Repository) ListActivities(ctx context.Context, pipelineID string) ([]domain.Activity, error) {
	var models []ActivityModel
	if err := r.db.WithContext(ctx).Where("pipeline_id = ?", pipelineID).Order("created_at DESC").Limit(200).Find(&models).Error; err != nil {
		return nil, err
	}
	items := make([]domain.Activity, len(models))
	for i, m := range models {
		items[i] = domain.Activity{ID: m.ID, PipelineID: m.PipelineID, ActorID: m.ActorID, LogRecordID: m.LogRecordID, Kind: m.Kind, Metadata: m.Metadata, CreatedAt: m.CreatedAt}
	}
	return items, nil
}
func (r *Repository) AppendAudit(ctx context.Context, a domain.AuditEvent) error {
	m := AuditModel{ID: a.ID, ActorID: a.ActorID, PipelineID: a.PipelineID, Action: a.Action, TargetType: a.TargetType, TargetID: a.TargetID, RequestID: a.RequestID, CreatedAt: a.CreatedAt}
	return mapError(r.db.WithContext(ctx).Create(&[]AuditModel{m}).Error)
}
func (r *Repository) ListAudits(ctx context.Context) ([]domain.AuditEvent, error) {
	var models []AuditModel
	if err := r.db.WithContext(ctx).Order("created_at DESC").Limit(1000).Find(&models).Error; err != nil {
		return nil, err
	}
	items := make([]domain.AuditEvent, len(models))
	for i, m := range models {
		items[i] = domain.AuditEvent{ID: m.ID, ActorID: m.ActorID, PipelineID: m.PipelineID, Action: m.Action, TargetType: m.TargetType, TargetID: m.TargetID, RequestID: m.RequestID, CreatedAt: m.CreatedAt}
	}
	return items, nil
}

func tokenFromModel(m RefreshTokenModel) domain.RefreshToken {
	return domain.RefreshToken{Hash: m.Hash, UserID: m.UserID, FamilyID: m.FamilyID, ExpiresAt: m.ExpiresAt, UsedAt: m.UsedAt, RevokedAt: m.RevokedAt}
}
func tokenModel(t domain.RefreshToken) RefreshTokenModel {
	return RefreshTokenModel{Hash: t.Hash, UserID: t.UserID, FamilyID: t.FamilyID, ExpiresAt: t.ExpiresAt, UsedAt: t.UsedAt, RevokedAt: t.RevokedAt}
}
func (r *Repository) StoreRefreshToken(ctx context.Context, t domain.RefreshToken) error {
	return mapError(r.db.WithContext(ctx).Create(&[]RefreshTokenModel{tokenModel(t)}).Error)
}
func (r *Repository) RefreshToken(ctx context.Context, hash string) (domain.RefreshToken, error) {
	var m RefreshTokenModel
	err := r.db.WithContext(ctx).First(&m, "hash = ?", hash).Error
	return tokenFromModel(m), mapError(err)
}
func (r *Repository) UpdateRefreshToken(ctx context.Context, t domain.RefreshToken) error {
	result := r.db.WithContext(ctx).Model(&RefreshTokenModel{}).Where("hash = ?", t.Hash).Updates(tokenModel(t))
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *Repository) ConsumeRefreshToken(ctx context.Context, hash string, now time.Time) (domain.RefreshToken, error) {
	var result domain.RefreshToken
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var m RefreshTokenModel
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&m, "hash = ?", hash).Error; err != nil {
			return mapError(err)
		}
		token := tokenFromModel(m)
		if err := token.CanRotate(now); err != nil {
			return err
		}
		token.UsedAt = &now
		if err := tx.Model(&RefreshTokenModel{}).Where("hash = ? AND used_at IS NULL AND revoked_at IS NULL", hash).Update("used_at", now).Error; err != nil {
			return err
		}
		result = token
		return nil
	})
	return result, err
}

func (r *Repository) RevokeTokenFamily(ctx context.Context, familyID string, now time.Time) error {
	return r.db.WithContext(ctx).Model(&RefreshTokenModel{}).Where("family_id = ? AND revoked_at IS NULL", familyID).Update("revoked_at", now).Error
}

func (r *Repository) DoIdempotent(ctx context.Context, scope string, fn func() (string, error)) (string, error) {
	entry := IdempotencyModel{Scope: scope, State: "running", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}
	result := r.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&entry)
	if result.Error != nil {
		return "", result.Error
	}
	if result.RowsAffected == 0 {
		var existing IdempotencyModel
		for i := 0; i < 100; i++ {
			if err := r.db.WithContext(ctx).First(&existing, "scope = ?", scope).Error; err != nil {
				return "", err
			}
			if existing.State == "done" {
				return existing.Value, nil
			}
			select {
			case <-ctx.Done():
				return "", ctx.Err()
			case <-time.After(10 * time.Millisecond):
			}
		}
		return "", errors.New("idempotency operation timed out")
	}
	value, err := fn()
	if err != nil {
		_ = r.db.WithContext(ctx).Delete(&IdempotencyModel{}, "scope = ?", scope).Error
		return "", err
	}
	if err := r.db.WithContext(ctx).Model(&IdempotencyModel{}).Where("scope = ?", scope).Updates(map[string]any{"state": "done", "value": value, "updated_at": time.Now().UTC()}).Error; err != nil {
		return "", err
	}
	return value, nil
}
