package application

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/wyw14/cry016/internal/domain"
)

type DiscoveryService struct {
	repo Repository
}

func NewDiscoveryService(repo Repository) *DiscoveryService {
	return &DiscoveryService{repo: repo}
}

func (s *DiscoveryService) Search(ctx context.Context, actorID, pipelineID string, filter SearchFilter) ([]domain.LogRecord, error) {
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return nil, err
	}
	member, _ := s.repo.WorkerLease(ctx, pipelineID, actorID)
	logRecords, err := s.repo.ListLogRecords(ctx, pipelineID)
	if err != nil {
		return nil, err
	}
	query := strings.ToLower(strings.TrimSpace(filter.Query))
	visible := make([]domain.LogRecord, 0, len(logRecords))
	for _, logRecord := range logRecords {
		if !domain.CanViewLogRecord(actor, logRecord, &member) {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(logRecord.Title+" "+logRecord.Body), query) {
			continue
		}
		if filter.AuthorID != "" && logRecord.CreatorID != filter.AuthorID {
			continue
		}
		if filter.Status != "" && logRecord.Status != filter.Status {
			continue
		}
		if filter.From != nil && logRecord.CreatedAt.Before(*filter.From) {
			continue
		}
		if filter.To != nil && logRecord.CreatedAt.After(*filter.To) {
			continue
		}
		if len(filter.Tags) > 0 && !containsAll(logRecord.Tags, filter.Tags) {
			continue
		}
		visible = append(visible, logRecord)
	}
	sort.SliceStable(visible, func(i, j int) bool {
		if filter.Sort == "priority" {
			return visible[i].Priority > visible[j].Priority
		}
		return visible[i].UpdatedAt.After(visible[j].UpdatedAt)
	})
	page, size := filter.Page, filter.PageSize
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}
	start := (page - 1) * size
	if start >= len(visible) {
		return []domain.LogRecord{}, nil
	}
	end := start + size
	if end > len(visible) {
		end = len(visible)
	}
	return visible[start:end], nil
}

func (s *DiscoveryService) RecentActivity(ctx context.Context, actorID, pipelineID string) ([]domain.Activity, error) {
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return nil, err
	}
	member, _ := s.repo.WorkerLease(ctx, pipelineID, actorID)
	items, err := s.repo.ListActivities(ctx, pipelineID)
	if err != nil {
		return nil, err
	}
	visible := make([]domain.Activity, 0, len(items))
	for _, item := range items {
		if item.LogRecordID == "" {
			visible = append(visible, item)
			continue
		}
		logRecord, err := s.repo.LogRecordByID(ctx, item.LogRecordID)
		if err == nil && domain.CanViewLogRecord(actor, logRecord, &member) {
			visible = append(visible, item)
		}
	}
	return visible, nil
}

func (s *DiscoveryService) PipelineStats(ctx context.Context, actorID, pipelineID string, now time.Time) (domain.Stats, error) {
	logRecords, err := s.Search(ctx, actorID, pipelineID, SearchFilter{Page: 1, PageSize: 100})
	if err != nil {
		return domain.Stats{}, err
	}
	stats := domain.Stats{Recent30Days: map[string]int{}, VisibleLogRecords: len(logRecords)}
	for _, logRecord := range logRecords {
		if logRecord.Status == domain.LogRecordPublished {
			stats.Published++
		}
		if logRecord.CreatedAt.After(now.AddDate(0, 0, -30)) {
			stats.Recent30Days[logRecord.CreatedAt.Format("2006-01-02")]++
		}
		comments, err := s.repo.ListComments(ctx, logRecord.ID)
		if err == nil {
			stats.Comments += len(comments)
		}
	}
	return stats, nil
}

func containsAll(have, want []string) bool {
	set := make(map[string]struct{}, len(have))
	for _, item := range have {
		set[strings.ToLower(item)] = struct{}{}
	}
	for _, item := range want {
		if _, ok := set[strings.ToLower(item)]; !ok {
			return false
		}
	}
	return true
}
