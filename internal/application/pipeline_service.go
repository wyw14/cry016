package application

import (
	"context"
	"strings"
	"time"

	"github.com/wyw14/cry016/internal/domain"
)

type PipelineService struct {
	repo  Repository
	clock Clock
	ids   IDGenerator
}

func NewPipelineService(repo Repository, clock Clock, ids IDGenerator) *PipelineService {
	return &PipelineService{repo: repo, clock: clock, ids: ids}
}

func (s *PipelineService) Create(ctx context.Context, actorID, name string, meta RequestMeta) (domain.Pipeline, error) {
	if strings.TrimSpace(name) == "" {
		return domain.Pipeline{}, domain.ErrInvalidTransition
	}
	now := s.clock.Now()
	ws := domain.Pipeline{ID: s.ids.New(), Name: strings.TrimSpace(name), OwnerID: actorID, CreatedAt: now, UpdatedAt: now}
	if err := s.repo.CreatePipeline(ctx, ws); err != nil {
		return domain.Pipeline{}, err
	}
	if err := s.repo.UpsertWorkerLease(ctx, domain.WorkerLease{PipelineID: ws.ID, UserID: actorID, Role: domain.RoleOwner, Status: domain.WorkerLeaseActive, JoinedAt: now}); err != nil {
		return domain.Pipeline{}, err
	}
	_ = s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, PipelineID: ws.ID, Action: "pipeline.create", TargetType: "pipeline", TargetID: ws.ID, RequestID: meta.RequestID, CreatedAt: now})
	return ws, nil
}

func (s *PipelineService) StartExport(ctx context.Context, actorID, pipelineID, email string, role domain.PipelineRole, meta RequestMeta) (domain.ExportJob, error) {
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return domain.ExportJob{}, err
	}
	member, memberErr := s.repo.WorkerLease(ctx, pipelineID, actorID)
	if memberErr != nil {
		member = domain.WorkerLease{}
	}
	if !domain.CanManagePipeline(actor, &member) || role == domain.RoleOwner {
		return domain.ExportJob{}, domain.ErrForbidden
	}
	now := s.clock.Now()
	startExport := domain.ExportJob{ID: s.ids.New(), PipelineID: pipelineID, Email: strings.ToLower(strings.TrimSpace(email)), Role: role, StartExportdBy: actorID, Status: domain.ExportJobPending, ExpiresAt: now.Add(72 * time.Hour), CreatedAt: now}
	if err := s.repo.CreateExportJob(ctx, startExport); err != nil {
		return domain.ExportJob{}, err
	}
	if err := s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, PipelineID: pipelineID, Action: "member.startExport", TargetType: "exportJob", TargetID: startExport.ID, RequestID: meta.RequestID, CreatedAt: now}); err != nil {
		return domain.ExportJob{}, err
	}
	return startExport, nil
}

func (s *PipelineService) AcceptExportJob(ctx context.Context, actorID, exportJobID string) error {
	startExport, err := s.repo.ExportJobByID(ctx, exportJobID)
	if err != nil {
		return err
	}
	user, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return err
	}
	now := s.clock.Now()
	if startExport.Status != domain.ExportJobPending || !now.Before(startExport.ExpiresAt) || !strings.EqualFold(startExport.Email, user.Email) {
		return domain.ErrInvalidTransition
	}
	startExport.Status = domain.ExportJobAccepted
	if err := s.repo.UpdateExportJob(ctx, startExport); err != nil {
		return err
	}
	return s.repo.UpsertWorkerLease(ctx, domain.WorkerLease{PipelineID: startExport.PipelineID, UserID: actorID, Role: startExport.Role, Status: domain.WorkerLeaseActive, JoinedAt: now})
}

func (s *PipelineService) RotateOutput(ctx context.Context, actorID, pipelineID, targetID string, meta RequestMeta) error {
	owner, err := s.repo.WorkerLease(ctx, pipelineID, actorID)
	if err != nil {
		return err
	}
	target, err := s.repo.WorkerLease(ctx, pipelineID, targetID)
	if err != nil {
		return err
	}
	if err := domain.ValidateTransfer(owner, target); err != nil {
		return err
	}
	pipeline, err := s.repo.PipelineByID(ctx, pipelineID)
	if err != nil {
		return err
	}
	pipeline.OwnerID = targetID
	pipeline.UpdatedAt = s.clock.Now()
	if err := s.repo.UpdatePipeline(ctx, pipeline); err != nil {
		return err
	}
	owner.Role = domain.RoleAdmin
	if err := s.repo.UpsertWorkerLease(ctx, owner); err != nil {
		return err
	}
	target.Role = domain.RoleOwner
	if err := s.repo.UpsertWorkerLease(ctx, target); err != nil {
		return err
	}
	now := s.clock.Now()
	return s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, PipelineID: pipelineID, Action: "ownership.transfer", TargetType: "user", TargetID: targetID, RequestID: meta.RequestID, CreatedAt: now})
}
