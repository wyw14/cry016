package application

import (
	"context"
	"strings"

	"github.com/wyw14/cry016/internal/domain"
)

type LogRecordService struct {
	repo  Repository
	clock Clock
	ids   IDGenerator
}

type CreateLogRecordInput struct {
	PipelineID string
	Title       string
	Body        string
	Type        string
	Visibility  domain.LogRecordVisibility
	Priority    int
	Tags        []string
	AssigneeID  string
}

func NewLogRecordService(repo Repository, clock Clock, ids IDGenerator) *LogRecordService {
	return &LogRecordService{repo: repo, clock: clock, ids: ids}
}

func (s *LogRecordService) Create(ctx context.Context, actorID, idempotencyKey string, in CreateLogRecordInput, meta RequestMeta) (domain.LogRecord, error) {
	member, err := s.repo.WorkerLease(ctx, in.PipelineID, actorID)
	if err != nil || member.Status != domain.WorkerLeaseActive || member.Role == domain.RoleVisitor {
		return domain.LogRecord{}, domain.ErrForbidden
	}
	if strings.TrimSpace(in.Title) == "" || idempotencyKey == "" {
		return domain.LogRecord{}, domain.ErrInvalidTransition
	}
	scope := domain.IdempotencyScope(in.PipelineID, actorID, "logRecord.create", idempotencyKey)
	logRecordID, err := s.repo.DoIdempotent(ctx, scope, func() (string, error) {
		now := s.clock.Now()
		logRecord := domain.LogRecord{ID: s.ids.New(), PipelineID: in.PipelineID, Title: strings.TrimSpace(in.Title), Body: in.Body, Type: in.Type, Visibility: in.Visibility, Status: domain.LogRecordDraft, Priority: in.Priority, Tags: append([]string(nil), in.Tags...), CreatorID: actorID, AssigneeID: in.AssigneeID, CreatedAt: now, UpdatedAt: now}
		if err := s.repo.CreateLogRecord(ctx, logRecord); err != nil {
			return "", err
		}
		if err := s.repo.AppendActivity(ctx, domain.Activity{ID: s.ids.New(), PipelineID: in.PipelineID, ActorID: actorID, LogRecordID: logRecord.ID, Kind: "logRecord.created", CreatedAt: now}); err != nil {
			return "", err
		}
		_ = s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, PipelineID: in.PipelineID, Action: "logRecord.create", TargetType: "logRecord", TargetID: logRecord.ID, RequestID: meta.RequestID, CreatedAt: now})
		return logRecord.ID, nil
	})
	if err != nil {
		return domain.LogRecord{}, err
	}
	return s.repo.LogRecordByID(ctx, logRecordID)
}

func (s *LogRecordService) Transition(ctx context.Context, actorID, logRecordID string, to domain.LogRecordStatus, meta RequestMeta) (domain.LogRecord, error) {
	logRecord, err := s.repo.LogRecordByID(ctx, logRecordID)
	if err != nil {
		return domain.LogRecord{}, err
	}
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return domain.LogRecord{}, err
	}
	member, _ := s.repo.WorkerLease(ctx, logRecord.PipelineID, actorID)
	if !domain.CanEditLogRecord(actor, logRecord, &member) || !logRecord.CanTransition(to) {
		return domain.LogRecord{}, domain.ErrForbidden
	}
	logRecord.Status = to
	logRecord.UpdatedAt = s.clock.Now()
	if err := s.repo.UpdateLogRecord(ctx, logRecord); err != nil {
		return domain.LogRecord{}, err
	}
	_ = s.repo.AppendActivity(ctx, domain.Activity{ID: s.ids.New(), PipelineID: logRecord.PipelineID, ActorID: actorID, LogRecordID: logRecord.ID, Kind: "logRecord." + string(to), CreatedAt: logRecord.UpdatedAt})
	_ = s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, PipelineID: logRecord.PipelineID, Action: "logRecord.transition", TargetType: "logRecord", TargetID: logRecord.ID, Metadata: map[string]any{"status": to}, RequestID: meta.RequestID, CreatedAt: logRecord.UpdatedAt})
	return logRecord, nil
}
