package application

import (
	"context"
	"strings"
	"time"

	"github.com/wyw14/cry014/internal/domain"
)

type ArchiveService struct {
	repo  Repository
	clock Clock
	ids   IDGenerator
}

func NewArchiveService(repo Repository, clock Clock, ids IDGenerator) *ArchiveService {
	return &ArchiveService{repo: repo, clock: clock, ids: ids}
}

func (s *ArchiveService) Create(ctx context.Context, actorID, name string, meta RequestMeta) (domain.Archive, error) {
	if strings.TrimSpace(name) == "" {
		return domain.Archive{}, domain.ErrInvalidTransition
	}
	now := s.clock.Now()
	ws := domain.Archive{ID: s.ids.New(), Name: strings.TrimSpace(name), OwnerID: actorID, CreatedAt: now, UpdatedAt: now}
	if err := s.repo.CreateArchive(ctx, ws); err != nil {
		return domain.Archive{}, err
	}
	if err := s.repo.UpsertMembership(ctx, domain.Membership{ArchiveID: ws.ID, UserID: actorID, Role: domain.RoleOwner, Status: domain.MembershipActive, JoinedAt: now}); err != nil {
		return domain.Archive{}, err
	}
	_ = s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, ArchiveID: ws.ID, Action: "archive.create", TargetType: "archive", TargetID: ws.ID, RequestID: meta.RequestID, CreatedAt: now})
	return ws, nil
}

func (s *ArchiveService) Invite(ctx context.Context, actorID, archiveID, email string, role domain.ArchiveRole, meta RequestMeta) (domain.Invitation, error) {
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return domain.Invitation{}, err
	}
	member, memberErr := s.repo.Membership(ctx, archiveID, actorID)
	if memberErr != nil {
		member = domain.Membership{}
	}
	if !domain.CanManageArchive(actor, &member) || role == domain.RoleOwner {
		return domain.Invitation{}, domain.ErrForbidden
	}
	now := s.clock.Now()
	invite := domain.Invitation{ID: s.ids.New(), ArchiveID: archiveID, Email: strings.ToLower(strings.TrimSpace(email)), Role: role, InvitedBy: actorID, Status: domain.InvitationPending, ExpiresAt: now.Add(72 * time.Hour), CreatedAt: now}
	if err := s.repo.CreateInvitation(ctx, invite); err != nil {
		return domain.Invitation{}, err
	}
	if err := s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, ArchiveID: archiveID, Action: "member.invite", TargetType: "invitation", TargetID: invite.ID, RequestID: meta.RequestID, CreatedAt: now}); err != nil {
		return domain.Invitation{}, err
	}
	return invite, nil
}

func (s *ArchiveService) AcceptInvitation(ctx context.Context, actorID, invitationID string) error {
	invite, err := s.repo.InvitationByID(ctx, invitationID)
	if err != nil {
		return err
	}
	user, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return err
	}
	now := s.clock.Now()
	if invite.Status != domain.InvitationPending || !now.Before(invite.ExpiresAt) || !strings.EqualFold(invite.Email, user.Email) {
		return domain.ErrInvalidTransition
	}
	invite.Status = domain.InvitationAccepted
	if err := s.repo.UpdateInvitation(ctx, invite); err != nil {
		return err
	}
	return s.repo.UpsertMembership(ctx, domain.Membership{ArchiveID: invite.ArchiveID, UserID: actorID, Role: invite.Role, Status: domain.MembershipActive, JoinedAt: now})
}

func (s *ArchiveService) TransferOwnership(ctx context.Context, actorID, archiveID, targetID string, meta RequestMeta) error {
	owner, err := s.repo.Membership(ctx, archiveID, actorID)
	if err != nil {
		return err
	}
	target, err := s.repo.Membership(ctx, archiveID, targetID)
	if err != nil {
		return err
	}
	if err := domain.ValidateTransfer(owner, target); err != nil {
		return err
	}
	archive, err := s.repo.ArchiveByID(ctx, archiveID)
	if err != nil {
		return err
	}
	archive.OwnerID = targetID
	archive.UpdatedAt = s.clock.Now()
	if err := s.repo.UpdateArchive(ctx, archive); err != nil {
		return err
	}
	owner.Role = domain.RoleAdmin
	if err := s.repo.UpsertMembership(ctx, owner); err != nil {
		return err
	}
	target.Role = domain.RoleOwner
	if err := s.repo.UpsertMembership(ctx, target); err != nil {
		return err
	}
	now := s.clock.Now()
	return s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, ArchiveID: archiveID, Action: "ownership.transfer", TargetType: "user", TargetID: targetID, RequestID: meta.RequestID, CreatedAt: now})
}
