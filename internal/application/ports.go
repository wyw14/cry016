package application

import (
	"context"
	"time"

	"github.com/wyw14/cry016/internal/domain"
)

type Repository interface {
	CreateUser(context.Context, domain.User) error
	UpdateUser(context.Context, domain.User) error
	UserByID(context.Context, string) (domain.User, error)
	UserByEmail(context.Context, string) (domain.User, error)
	ListUsers(context.Context) ([]domain.User, error)

	CreatePipeline(context.Context, domain.Pipeline) error
	UpdatePipeline(context.Context, domain.Pipeline) error
	PipelineByID(context.Context, string) (domain.Pipeline, error)
	ListPipelines(context.Context) ([]domain.Pipeline, error)
	UpsertWorkerLease(context.Context, domain.WorkerLease) error
	WorkerLease(context.Context, string, string) (domain.WorkerLease, error)
	ListWorkerLeases(context.Context, string) ([]domain.WorkerLease, error)
	RotateOutput(context.Context, string, string, string) error

	CreateExportJob(context.Context, domain.ExportJob) error
	ExportJobByID(context.Context, string) (domain.ExportJob, error)
	UpdateExportJob(context.Context, domain.ExportJob) error
	ListExportJobs(context.Context, string) ([]domain.ExportJob, error)

	CreateLogRecord(context.Context, domain.LogRecord) error
	UpdateLogRecord(context.Context, domain.LogRecord) error
	LogRecordByID(context.Context, string) (domain.LogRecord, error)
	ListLogRecords(context.Context, string) ([]domain.LogRecord, error)
	CreateComment(context.Context, domain.Comment) error
	ListComments(context.Context, string) ([]domain.Comment, error)

	AppendActivity(context.Context, domain.Activity) error
	ListActivities(context.Context, string) ([]domain.Activity, error)
	AppendAudit(context.Context, domain.AuditEvent) error
	ListAudits(context.Context) ([]domain.AuditEvent, error)

	StoreRefreshToken(context.Context, domain.RefreshToken) error
	RefreshToken(context.Context, string) (domain.RefreshToken, error)
	UpdateRefreshToken(context.Context, domain.RefreshToken) error
	ConsumeRefreshToken(context.Context, string, time.Time) (domain.RefreshToken, error)
	RevokeTokenFamily(context.Context, string, time.Time) error

	DoIdempotent(context.Context, string, func() (string, error)) (string, error)
}

type Clock interface {
	Now() time.Time
}

type IDGenerator interface {
	New() string
}

type PasswordHasher interface {
	Hash(string) (string, error)
	Compare(string, string) error
}

type TokenManager interface {
	IssueAccess(user domain.User) (string, error)
	ParseAccess(string) (string, error)
	NewRefreshToken() (plain, hash, familyID string, err error)
	HashRefresh(string) string
}

type RequestMeta struct {
	RequestID string
}

type SearchFilter struct {
	Query    string
	Tags     []string
	AuthorID string
	Status   domain.LogRecordStatus
	From     *time.Time
	To       *time.Time
	Page     int
	PageSize int
	Sort     string
}
