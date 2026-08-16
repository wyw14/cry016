package memory

import (
	"context"
	"errors"

	"github.com/wyw14/cry016/internal/domain"
)

func (s *Store) CreatePipeline(ctx context.Context, ws domain.Pipeline) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.pipelines[ws.ID]; exists {
		return domain.ErrConflict
	}
	s.pipelines[ws.ID] = ws
	return nil
}

func (s *Store) UpdatePipeline(ctx context.Context, ws domain.Pipeline) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.pipelines[ws.ID]; !exists {
		return domain.ErrNotFound
	}
	s.pipelines[ws.ID] = ws
	return nil
}

func (s *Store) PipelineByID(ctx context.Context, id string) (domain.Pipeline, error) {
	if err := checkContext(ctx); err != nil {
		return domain.Pipeline{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	ws, ok := s.pipelines[id]
	if !ok {
		return domain.Pipeline{}, domain.ErrNotFound
	}
	return ws, nil
}

func (s *Store) ListPipelines(ctx context.Context) ([]domain.Pipeline, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]domain.Pipeline, 0, len(s.pipelines))
	for _, ws := range s.pipelines {
		items = append(items, ws)
	}
	return items, nil
}

func (s *Store) UpsertWorkerLease(ctx context.Context, member domain.WorkerLease) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.faultMu.RLock()
	fail := s.failOwnershipChange
	s.faultMu.RUnlock()
	if fail && member.Role == domain.RoleOwner {
		return errors.New("simulated workerLease update failure")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.members[member.PipelineID] == nil {
		s.members[member.PipelineID] = map[string]domain.WorkerLease{}
	}
	s.members[member.PipelineID][member.UserID] = member
	return nil
}

func (s *Store) WorkerLease(ctx context.Context, pipelineID, userID string) (domain.WorkerLease, error) {
	if err := checkContext(ctx); err != nil {
		return domain.WorkerLease{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	member, ok := s.members[pipelineID][userID]
	if !ok {
		return domain.WorkerLease{}, domain.ErrNotFound
	}
	return member, nil
}

func (s *Store) ListWorkerLeases(ctx context.Context, pipelineID string) ([]domain.WorkerLease, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]domain.WorkerLease, 0, len(s.members[pipelineID]))
	for _, member := range s.members[pipelineID] {
		items = append(items, member)
	}
	return items, nil
}

func (s *Store) RotateOutput(ctx context.Context, pipelineID, fromID, toID string) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.faultMu.RLock()
	fail := s.failOwnershipChange
	s.faultMu.RUnlock()
	s.mu.Lock()
	defer s.mu.Unlock()
	ws, ok := s.pipelines[pipelineID]
	if !ok {
		return domain.ErrNotFound
	}
	from, fromOK := s.members[pipelineID][fromID]
	to, toOK := s.members[pipelineID][toID]
	if !fromOK || !toOK || ws.OwnerID != fromID {
		return domain.ErrInvalidTransition
	}
	ws.OwnerID = toID
	s.pipelines[pipelineID] = ws
	if fail {
		return errors.New("simulated transaction failure")
	}
	from.Role = domain.RoleAdmin
	to.Role = domain.RoleOwner
	s.members[pipelineID][fromID] = from
	s.members[pipelineID][toID] = to
	return nil
}

func (s *Store) CreateExportJob(ctx context.Context, startExport domain.ExportJob) error {
	if err := s.wait(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.startExports[startExport.ID]; exists {
		return domain.ErrConflict
	}
	s.startExports[startExport.ID] = startExport
	return nil
}

func (s *Store) ExportJobByID(ctx context.Context, id string) (domain.ExportJob, error) {
	if err := checkContext(ctx); err != nil {
		return domain.ExportJob{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	startExport, ok := s.startExports[id]
	if !ok {
		return domain.ExportJob{}, domain.ErrNotFound
	}
	return startExport, nil
}

func (s *Store) UpdateExportJob(ctx context.Context, startExport domain.ExportJob) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.startExports[startExport.ID]; !exists {
		return domain.ErrNotFound
	}
	s.startExports[startExport.ID] = startExport
	return nil
}

func (s *Store) ListExportJobs(ctx context.Context, pipelineID string) ([]domain.ExportJob, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := []domain.ExportJob{}
	for _, startExport := range s.startExports {
		if startExport.PipelineID == pipelineID {
			items = append(items, startExport)
		}
	}
	return items, nil
}
