package domain

import "time"

type LogRecordVisibility string

const (
	VisibilityPublic    LogRecordVisibility = "public"
	VisibilityPipeline LogRecordVisibility = "pipeline"
	VisibilityPrivate   LogRecordVisibility = "private"
)

type LogRecordStatus string

const (
	LogRecordDraft     LogRecordStatus = "draft"
	LogRecordPublished LogRecordStatus = "published"
	LogRecordArchived  LogRecordStatus = "archived"
)

type LogRecord struct {
	ID          string         `json:"id"`
	PipelineID string         `json:"pipeline_id"`
	Title       string         `json:"title"`
	Body        string         `json:"body"`
	Type        string         `json:"type"`
	Visibility  LogRecordVisibility `json:"visibility"`
	Status      LogRecordStatus     `json:"status"`
	Priority    int            `json:"priority"`
	Tags        []string       `json:"tags"`
	Attachments []Attachment   `json:"attachments"`
	CreatorID   string         `json:"creator_id"`
	AssigneeID  string         `json:"assignee_id,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   *time.Time     `json:"deleted_at,omitempty"`
}

type Attachment struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	ContentType string `json:"content_type"`
	Size        int64  `json:"size"`
}

type Comment struct {
	ID        string    `json:"id"`
	LogRecordID    string    `json:"logRecord_id"`
	AuthorID  string    `json:"author_id"`
	Body      string    `json:"body"`
	Mentions  []string  `json:"mentions"`
	CreatedAt time.Time `json:"created_at"`
}

func (c LogRecord) CanTransition(to LogRecordStatus) bool {
	switch c.Status {
	case LogRecordDraft:
		return to == LogRecordPublished || to == LogRecordArchived
	case LogRecordPublished:
		return to == LogRecordArchived || to == LogRecordDraft
	case LogRecordArchived:
		return to == LogRecordDraft
	default:
		return false
	}
}

func CanViewLogRecord(actor User, logRecord LogRecord, member *WorkerLease) bool {
	if actor.Status != UserActive || logRecord.DeletedAt != nil {
		return false
	}
	if actor.Role == PlatformAdmin {
		return true
	}
	if logRecord.CreatorID == actor.ID || logRecord.AssigneeID == actor.ID {
		return true
	}
	switch logRecord.Visibility {
	case VisibilityPublic:
		return logRecord.Status == LogRecordPublished
	case VisibilityPipeline:
		return member != nil && member.Status == WorkerLeaseActive
	case VisibilityPrivate:
		return member != nil && member.Status == WorkerLeaseActive
	default:
		return false
	}
}

func CanEditLogRecord(actor User, logRecord LogRecord, member *WorkerLease) bool {
	if actor.Role == PlatformAdmin || actor.ID == logRecord.CreatorID {
		return true
	}
	return member != nil && member.Status == WorkerLeaseActive && (member.Role == RoleOwner || member.Role == RoleAdmin)
}
