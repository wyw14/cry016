package application_test

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/wyw14/cry016/internal/application"
	"github.com/wyw14/cry016/internal/domain"
	"github.com/wyw14/cry016/internal/repository/memory"
	"github.com/wyw14/cry016/internal/service"
)

var testNow = time.Date(2026, 8, 16, 3, 0, 0, 0, time.UTC)

func seedIdentity(t *testing.T, repo *memory.Store, id, email string, role domain.PlatformRole) domain.User {
	t.Helper()
	user := domain.User{ID: id, Email: email, PasswordHash: "hash", DisplayName: id, Role: role, Status: domain.UserActive, CreatedAt: testNow, UpdatedAt: testNow}
	if err := repo.CreateUser(context.Background(), user); err != nil {
		t.Fatal(err)
	}
	return user
}

func seedPipeline(t *testing.T, repo *memory.Store, id string, owner domain.User, members ...domain.User) domain.Pipeline {
	t.Helper()
	ws := domain.Pipeline{ID: id, Name: "studio", OwnerID: owner.ID, CreatedAt: testNow, UpdatedAt: testNow}
	if err := repo.CreatePipeline(context.Background(), ws); err != nil {
		t.Fatal(err)
	}
	if err := repo.UpsertWorkerLease(context.Background(), domain.WorkerLease{PipelineID: id, UserID: owner.ID, Role: domain.RoleOwner, Status: domain.WorkerLeaseActive, JoinedAt: testNow}); err != nil {
		t.Fatal(err)
	}
	for _, user := range members {
		if err := repo.UpsertWorkerLease(context.Background(), domain.WorkerLease{PipelineID: id, UserID: user.ID, Role: domain.RoleMember, Status: domain.WorkerLeaseActive, JoinedAt: testNow}); err != nil {
			t.Fatal(err)
		}
	}
	return ws
}

func TestPipelineViewsRespectLogRecordVisibility(t *testing.T) {
	repo := memory.New()
	owner := seedIdentity(t, repo, "owner", "owner@example.test", domain.PlatformUser)
	member := seedIdentity(t, repo, "member", "member@example.test", domain.PlatformUser)
	ws := seedPipeline(t, repo, "pipeline", owner, member)
	logRecords := []domain.LogRecord{
		{ID: "public", PipelineID: ws.ID, Title: "published public", Visibility: domain.VisibilityPublic, Status: domain.LogRecordPublished, CreatorID: owner.ID, CreatedAt: testNow, UpdatedAt: testNow},
		{ID: "pipeline", PipelineID: ws.ID, Title: "team design", Visibility: domain.VisibilityPipeline, Status: domain.LogRecordPublished, CreatorID: owner.ID, CreatedAt: testNow, UpdatedAt: testNow},
		{ID: "private", PipelineID: ws.ID, Title: "secret boss", Visibility: domain.VisibilityPrivate, Status: domain.LogRecordDraft, CreatorID: owner.ID, CreatedAt: testNow, UpdatedAt: testNow},
	}
	for _, logRecord := range logRecords {
		if err := repo.CreateLogRecord(context.Background(), logRecord); err != nil {
			t.Fatal(err)
		}
		if err := repo.AppendActivity(context.Background(), domain.Activity{ID: "a-" + logRecord.ID, PipelineID: ws.ID, ActorID: owner.ID, LogRecordID: logRecord.ID, Kind: "logRecord.updated", CreatedAt: testNow}); err != nil {
			t.Fatal(err)
		}
	}
	if err := repo.CreateComment(context.Background(), domain.Comment{ID: "c-private", LogRecordID: "private", AuthorID: owner.ID, Body: "hidden", CreatedAt: testNow}); err != nil {
		t.Fatal(err)
	}

	discovery := application.NewDiscoveryService(repo)
	items, err := discovery.Search(context.Background(), member.ID, ws.ID, application.SearchFilter{Page: 1, PageSize: 100})
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("search leaked or hid logRecords: got %d, want 2", len(items))
	}
	for _, logRecord := range items {
		if logRecord.ID == "private" {
			t.Fatal("private logRecord leaked through search")
		}
	}
	activity, err := discovery.RecentActivity(context.Background(), member.ID, ws.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(activity) != 2 {
		t.Fatalf("activity leaked private logRecord: got %d, want 2", len(activity))
	}
	stats, err := discovery.PipelineStats(context.Background(), member.ID, ws.ID, testNow)
	if err != nil {
		t.Fatal(err)
	}
	if stats.VisibleLogRecords != 2 || stats.Comments != 0 {
		t.Fatalf("stats leaked private data: %+v", stats)
	}
}

func TestRefreshOnlyOneConcurrentRotationSucceeds(t *testing.T) {
	repo := memory.New()
	clock := service.FixedClock{Time: testNow}
	tokenManager := service.JWTManager{Secret: []byte("0123456789abcdef0123456789abcdef"), AccessTTL: 15 * time.Minute, Clock: clock.Now}
	hasher := service.BcryptHasher{Cost: 4}
	auth := application.NewAuthService(repo, clock, service.UUIDGenerator{}, hasher, tokenManager, 24*time.Hour)
	if _, err := auth.Register(context.Background(), "player@example.test", "a-secure-password", "Player"); err != nil {
		t.Fatal(err)
	}
	tokens, err := auth.Login(context.Background(), "player@example.test", "a-secure-password")
	if err != nil {
		t.Fatal(err)
	}

	const workers = 24
	start := make(chan struct{})
	var successes atomic.Int32
	var replays atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, err := auth.Refresh(context.Background(), tokens.RefreshToken)
			switch {
			case err == nil:
				successes.Add(1)
			case errors.Is(err, domain.ErrTokenReplayed):
				replays.Add(1)
			case errors.Is(err, domain.ErrTokenRevoked), errors.Is(err, domain.ErrNotFound):
				replays.Add(1)
			default:
				t.Errorf("unexpected refresh error: %v", err)
			}
		}()
	}
	close(start)
	wg.Wait()
	if got := successes.Load(); got != 1 {
		t.Fatalf("refresh token rotated %d times, want exactly 1", got)
	}
	if got := replays.Load(); got != workers-1 {
		t.Fatalf("replay count %d, want %d", got, workers-1)
	}
}

func TestRepeatedCreateReturnsSingleLogRecord(t *testing.T) {
	repo := memory.New()
	owner := seedIdentity(t, repo, "owner", "owner@example.test", domain.PlatformUser)
	ws := seedPipeline(t, repo, "pipeline", owner)
	serviceUnderTest := application.NewLogRecordService(repo, service.FixedClock{Time: testNow}, service.UUIDGenerator{})

	const workers = 20
	start := make(chan struct{})
	ids := make(chan string, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			logRecord, err := serviceUnderTest.Create(context.Background(), owner.ID, "client-request-77", application.CreateLogRecordInput{PipelineID: ws.ID, Title: "Shared mechanic", Type: "mechanic", Visibility: domain.VisibilityPipeline}, application.RequestMeta{RequestID: "request"})
			if err != nil {
				t.Errorf("create logRecord: %v", err)
				return
			}
			ids <- logRecord.ID
		}()
	}
	close(start)
	wg.Wait()
	close(ids)
	var first string
	for id := range ids {
		if first == "" {
			first = id
		}
		if id != first {
			t.Fatalf("idempotent requests returned different IDs: %s and %s", first, id)
		}
	}
	logRecords, err := repo.ListLogRecords(context.Background(), ws.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(logRecords) != 1 {
		t.Fatalf("created %d logRecords, want 1", len(logRecords))
	}
}

func TestCanceledStartExportLeavesNoSideEffects(t *testing.T) {
	repo := memory.New()
	owner := seedIdentity(t, repo, "owner", "owner@example.test", domain.PlatformUser)
	ws := seedPipeline(t, repo, "pipeline", owner)
	repo.SetDelay(200 * time.Millisecond)
	pipelineService := application.NewPipelineService(repo, service.FixedClock{Time: testNow}, service.UUIDGenerator{})
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	_, err := pipelineService.StartExport(ctx, owner.ID, ws.ID, "new@example.test", domain.RoleMember, application.RequestMeta{RequestID: "cancelled"})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("startExport error = %v, want deadline exceeded", err)
	}
	startExports, err := repo.ListExportJobs(context.Background(), ws.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(startExports) != 0 {
		t.Fatalf("cancelled request created %d exportJobs", len(startExports))
	}
	audits, err := repo.ListAudits(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(audits) != 0 {
		t.Fatalf("cancelled request wrote %d audit events", len(audits))
	}
}

func TestOwnershipTransferFailureKeepsOriginalOwner(t *testing.T) {
	repo := memory.New()
	owner := seedIdentity(t, repo, "owner", "owner@example.test", domain.PlatformUser)
	target := seedIdentity(t, repo, "target", "target@example.test", domain.PlatformUser)
	ws := seedPipeline(t, repo, "pipeline", owner, target)
	repo.SetOwnershipFailure(true)
	pipelineService := application.NewPipelineService(repo, service.FixedClock{Time: testNow}, service.UUIDGenerator{})
	err := pipelineService.RotateOutput(context.Background(), owner.ID, ws.ID, target.ID, application.RequestMeta{RequestID: "transfer"})
	if err == nil {
		t.Fatal("expected simulated transfer failure")
	}
	after, _ := repo.PipelineByID(context.Background(), ws.ID)
	oldWorkerLease, _ := repo.WorkerLease(context.Background(), ws.ID, owner.ID)
	newWorkerLease, _ := repo.WorkerLease(context.Background(), ws.ID, target.ID)
	if after.OwnerID != owner.ID || oldWorkerLease.Role != domain.RoleOwner || newWorkerLease.Role != domain.RoleMember {
		t.Fatalf("failed transfer changed state: pipeline=%+v old=%+v target=%+v", after, oldWorkerLease, newWorkerLease)
	}
}
