package application

import (
	"context"
	"strings"

	"github.com/wyw14/cry014/internal/domain"
)

type IllnessCaseService struct {
	repo  Repository
	clock Clock
	ids   IDGenerator
}

type CreateIllnessCaseInput struct {
	ArchiveID string
	Title       string
	Body        string
	Type        string
	Visibility  domain.IllnessCaseVisibility
	Priority    int
	Tags        []string
	AssigneeID  string
}

func NewIllnessCaseService(repo Repository, clock Clock, ids IDGenerator) *IllnessCaseService {
	return &IllnessCaseService{repo: repo, clock: clock, ids: ids}
}

func (s *IllnessCaseService) Create(ctx context.Context, actorID, idempotencyKey string, in CreateIllnessCaseInput, meta RequestMeta) (domain.IllnessCase, error) {
	member, err := s.repo.Membership(ctx, in.ArchiveID, actorID)
	if err != nil || member.Status != domain.MembershipActive || member.Role == domain.RoleVisitor {
		return domain.IllnessCase{}, domain.ErrForbidden
	}
	if strings.TrimSpace(in.Title) == "" || idempotencyKey == "" {
		return domain.IllnessCase{}, domain.ErrInvalidTransition
	}
	scope := domain.IdempotencyScope(in.ArchiveID, actorID, "illnessCase.create", idempotencyKey)
	illnessCaseID, err := s.repo.DoIdempotent(ctx, scope, func() (string, error) {
		now := s.clock.Now()
		illnessCase := domain.IllnessCase{ID: s.ids.New(), ArchiveID: in.ArchiveID, Title: strings.TrimSpace(in.Title), Body: in.Body, Type: in.Type, Visibility: in.Visibility, Status: domain.IllnessCaseDraft, Priority: in.Priority, Tags: append([]string(nil), in.Tags...), CreatorID: actorID, AssigneeID: in.AssigneeID, CreatedAt: now, UpdatedAt: now}
		if err := s.repo.CreateIllnessCase(ctx, illnessCase); err != nil {
			return "", err
		}
		if err := s.repo.AppendActivity(ctx, domain.Activity{ID: s.ids.New(), ArchiveID: in.ArchiveID, ActorID: actorID, IllnessCaseID: illnessCase.ID, Kind: "illnessCase.created", CreatedAt: now}); err != nil {
			return "", err
		}
		_ = s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, ArchiveID: in.ArchiveID, Action: "illnessCase.create", TargetType: "illnessCase", TargetID: illnessCase.ID, RequestID: meta.RequestID, CreatedAt: now})
		return illnessCase.ID, nil
	})
	if err != nil {
		return domain.IllnessCase{}, err
	}
	return s.repo.IllnessCaseByID(ctx, illnessCaseID)
}

func (s *IllnessCaseService) Transition(ctx context.Context, actorID, illnessCaseID string, to domain.IllnessCaseStatus, meta RequestMeta) (domain.IllnessCase, error) {
	illnessCase, err := s.repo.IllnessCaseByID(ctx, illnessCaseID)
	if err != nil {
		return domain.IllnessCase{}, err
	}
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return domain.IllnessCase{}, err
	}
	member, _ := s.repo.Membership(ctx, illnessCase.ArchiveID, actorID)
	if !domain.CanEditIllnessCase(actor, illnessCase, &member) || !illnessCase.CanTransition(to) {
		return domain.IllnessCase{}, domain.ErrForbidden
	}
	illnessCase.Status = to
	illnessCase.UpdatedAt = s.clock.Now()
	if err := s.repo.UpdateIllnessCase(ctx, illnessCase); err != nil {
		return domain.IllnessCase{}, err
	}
	_ = s.repo.AppendActivity(ctx, domain.Activity{ID: s.ids.New(), ArchiveID: illnessCase.ArchiveID, ActorID: actorID, IllnessCaseID: illnessCase.ID, Kind: "illnessCase." + string(to), CreatedAt: illnessCase.UpdatedAt})
	_ = s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, ArchiveID: illnessCase.ArchiveID, Action: "illnessCase.transition", TargetType: "illnessCase", TargetID: illnessCase.ID, Metadata: map[string]any{"status": to}, RequestID: meta.RequestID, CreatedAt: illnessCase.UpdatedAt})
	return illnessCase, nil
}
