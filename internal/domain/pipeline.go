package domain

import "time"

type PipelineRole string

const (
	RoleOwner   PipelineRole = "owner"
	RoleAdmin   PipelineRole = "admin"
	RoleMember  PipelineRole = "member"
	RoleVisitor PipelineRole = "visitor"
)

type WorkerLeaseStatus string

const (
	WorkerLeaseStartExportd WorkerLeaseStatus = "startExportd"
	WorkerLeaseActive  WorkerLeaseStatus = "active"
	WorkerLeaseLeft    WorkerLeaseStatus = "left"
	WorkerLeaseRemoved WorkerLeaseStatus = "removed"
)

type Pipeline struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	OwnerID   string    `json:"owner_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type WorkerLease struct {
	PipelineID string           `json:"pipeline_id"`
	UserID      string           `json:"user_id"`
	Role        PipelineRole    `json:"role"`
	Status      WorkerLeaseStatus `json:"status"`
	JoinedAt    time.Time        `json:"joined_at"`
}

type ExportJobStatus string

const (
	ExportJobPending  ExportJobStatus = "pending"
	ExportJobAccepted ExportJobStatus = "accepted"
	ExportJobExpired  ExportJobStatus = "expired"
	ExportJobRevoked  ExportJobStatus = "revoked"
)

type ExportJob struct {
	ID          string           `json:"id"`
	PipelineID string           `json:"pipeline_id"`
	Email       string           `json:"email"`
	Role        PipelineRole    `json:"role"`
	StartExportdBy   string           `json:"startExportd_by"`
	Status      ExportJobStatus `json:"status"`
	ExpiresAt   time.Time        `json:"expires_at"`
	CreatedAt   time.Time        `json:"created_at"`
}

func CanManagePipeline(user User, member *WorkerLease) bool {
	if user.Role == PlatformAdmin {
		return true
	}
	return member != nil && member.Status == WorkerLeaseActive && (member.Role == RoleOwner || member.Role == RoleAdmin)
}

func ValidateTransfer(owner WorkerLease, target WorkerLease) error {
	if owner.Status != WorkerLeaseActive || owner.Role != RoleOwner {
		return ErrForbidden
	}
	if target.Status != WorkerLeaseActive || target.Role == RoleVisitor {
		return ErrInvalidTransition
	}
	return nil
}
