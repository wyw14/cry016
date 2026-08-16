package memory

import (
	"context"
	"sort"

	"github.com/wyw14/cry016/internal/domain"
)

func (s *Store) CreateLogRecord(ctx context.Context, logRecord domain.LogRecord) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.logRecords[logRecord.ID]; exists {
		return domain.ErrConflict
	}
	s.logRecords[logRecord.ID] = cloneLogRecord(logRecord)
	return nil
}

func (s *Store) UpdateLogRecord(ctx context.Context, logRecord domain.LogRecord) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.logRecords[logRecord.ID]; !exists {
		return domain.ErrNotFound
	}
	s.logRecords[logRecord.ID] = cloneLogRecord(logRecord)
	return nil
}

func (s *Store) LogRecordByID(ctx context.Context, id string) (domain.LogRecord, error) {
	if err := checkContext(ctx); err != nil {
		return domain.LogRecord{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	logRecord, ok := s.logRecords[id]
	if !ok {
		return domain.LogRecord{}, domain.ErrNotFound
	}
	return cloneLogRecord(logRecord), nil
}

func (s *Store) ListLogRecords(ctx context.Context, pipelineID string) ([]domain.LogRecord, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]domain.LogRecord, 0, len(s.logRecords))
	for _, logRecord := range s.logRecords {
		if logRecord.PipelineID == pipelineID && logRecord.DeletedAt == nil {
			items = append(items, cloneLogRecord(logRecord))
		}
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].UpdatedAt.After(items[j].UpdatedAt) })
	return items, nil
}

func (s *Store) CreateComment(ctx context.Context, comment domain.Comment) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.logRecords[comment.LogRecordID]; !exists {
		return domain.ErrNotFound
	}
	comment.Mentions = append([]string(nil), comment.Mentions...)
	s.comments[comment.LogRecordID] = append(s.comments[comment.LogRecordID], comment)
	return nil
}

func (s *Store) ListComments(ctx context.Context, logRecordID string) ([]domain.Comment, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := append([]domain.Comment(nil), s.comments[logRecordID]...)
	for i := range items {
		items[i].Mentions = append([]string(nil), items[i].Mentions...)
	}
	return items, nil
}

func (s *Store) AppendActivity(ctx context.Context, activity domain.Activity) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.activities[activity.PipelineID] = append(s.activities[activity.PipelineID], activity)
	return nil
}

func (s *Store) ListActivities(ctx context.Context, pipelineID string) ([]domain.Activity, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]domain.Activity(nil), s.activities[pipelineID]...), nil
}

func (s *Store) AppendAudit(ctx context.Context, audit domain.AuditEvent) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.audits = append(s.audits, audit)
	return nil
}

func (s *Store) ListAudits(ctx context.Context) ([]domain.AuditEvent, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]domain.AuditEvent(nil), s.audits...), nil
}
