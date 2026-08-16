package memory

import (
	"context"
	"errors"

	"github.com/wyw14/cry014/internal/domain"
)

func (s *Store) CreateArchive(ctx context.Context, ws domain.Archive) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.archives[ws.ID]; exists {
		return domain.ErrConflict
	}
	s.archives[ws.ID] = ws
	return nil
}

func (s *Store) UpdateArchive(ctx context.Context, ws domain.Archive) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.archives[ws.ID]; !exists {
		return domain.ErrNotFound
	}
	s.archives[ws.ID] = ws
	return nil
}

func (s *Store) ArchiveByID(ctx context.Context, id string) (domain.Archive, error) {
	if err := checkContext(ctx); err != nil {
		return domain.Archive{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	ws, ok := s.archives[id]
	if !ok {
		return domain.Archive{}, domain.ErrNotFound
	}
	return ws, nil
}

func (s *Store) ListArchives(ctx context.Context) ([]domain.Archive, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]domain.Archive, 0, len(s.archives))
	for _, ws := range s.archives {
		items = append(items, ws)
	}
	return items, nil
}

func (s *Store) UpsertMembership(ctx context.Context, member domain.Membership) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.faultMu.RLock()
	fail := s.failOwnershipChange
	s.faultMu.RUnlock()
	if fail && member.Role == domain.RoleOwner {
		return errors.New("simulated membership update failure")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.members[member.ArchiveID] == nil {
		s.members[member.ArchiveID] = map[string]domain.Membership{}
	}
	s.members[member.ArchiveID][member.UserID] = member
	return nil
}

func (s *Store) Membership(ctx context.Context, archiveID, userID string) (domain.Membership, error) {
	if err := checkContext(ctx); err != nil {
		return domain.Membership{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	member, ok := s.members[archiveID][userID]
	if !ok {
		return domain.Membership{}, domain.ErrNotFound
	}
	return member, nil
}

func (s *Store) ListMemberships(ctx context.Context, archiveID string) ([]domain.Membership, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]domain.Membership, 0, len(s.members[archiveID]))
	for _, member := range s.members[archiveID] {
		items = append(items, member)
	}
	return items, nil
}

func (s *Store) TransferOwnership(ctx context.Context, archiveID, fromID, toID string) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.faultMu.RLock()
	fail := s.failOwnershipChange
	s.faultMu.RUnlock()
	s.mu.Lock()
	defer s.mu.Unlock()
	ws, ok := s.archives[archiveID]
	if !ok {
		return domain.ErrNotFound
	}
	from, fromOK := s.members[archiveID][fromID]
	to, toOK := s.members[archiveID][toID]
	if !fromOK || !toOK || ws.OwnerID != fromID {
		return domain.ErrInvalidTransition
	}
	ws.OwnerID = toID
	s.archives[archiveID] = ws
	if fail {
		return errors.New("simulated transaction failure")
	}
	from.Role = domain.RoleAdmin
	to.Role = domain.RoleOwner
	s.members[archiveID][fromID] = from
	s.members[archiveID][toID] = to
	return nil
}

func (s *Store) CreateInvitation(ctx context.Context, invite domain.Invitation) error {
	if err := s.wait(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.invites[invite.ID]; exists {
		return domain.ErrConflict
	}
	s.invites[invite.ID] = invite
	return nil
}

func (s *Store) InvitationByID(ctx context.Context, id string) (domain.Invitation, error) {
	if err := checkContext(ctx); err != nil {
		return domain.Invitation{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	invite, ok := s.invites[id]
	if !ok {
		return domain.Invitation{}, domain.ErrNotFound
	}
	return invite, nil
}

func (s *Store) UpdateInvitation(ctx context.Context, invite domain.Invitation) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.invites[invite.ID]; !exists {
		return domain.ErrNotFound
	}
	s.invites[invite.ID] = invite
	return nil
}

func (s *Store) ListInvitations(ctx context.Context, archiveID string) ([]domain.Invitation, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := []domain.Invitation{}
	for _, invite := range s.invites {
		if invite.ArchiveID == archiveID {
			items = append(items, invite)
		}
	}
	return items, nil
}
