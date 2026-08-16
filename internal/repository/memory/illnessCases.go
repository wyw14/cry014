package memory

import (
	"context"
	"sort"

	"github.com/wyw14/cry014/internal/domain"
)

func (s *Store) CreateIllnessCase(ctx context.Context, illnessCase domain.IllnessCase) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.illnessCases[illnessCase.ID]; exists {
		return domain.ErrConflict
	}
	s.illnessCases[illnessCase.ID] = cloneIllnessCase(illnessCase)
	return nil
}

func (s *Store) UpdateIllnessCase(ctx context.Context, illnessCase domain.IllnessCase) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.illnessCases[illnessCase.ID]; !exists {
		return domain.ErrNotFound
	}
	s.illnessCases[illnessCase.ID] = cloneIllnessCase(illnessCase)
	return nil
}

func (s *Store) IllnessCaseByID(ctx context.Context, id string) (domain.IllnessCase, error) {
	if err := checkContext(ctx); err != nil {
		return domain.IllnessCase{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	illnessCase, ok := s.illnessCases[id]
	if !ok {
		return domain.IllnessCase{}, domain.ErrNotFound
	}
	return cloneIllnessCase(illnessCase), nil
}

func (s *Store) ListIllnessCases(ctx context.Context, archiveID string) ([]domain.IllnessCase, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]domain.IllnessCase, 0, len(s.illnessCases))
	for _, illnessCase := range s.illnessCases {
		if illnessCase.ArchiveID == archiveID && illnessCase.DeletedAt == nil {
			items = append(items, cloneIllnessCase(illnessCase))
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
	if _, exists := s.illnessCases[comment.IllnessCaseID]; !exists {
		return domain.ErrNotFound
	}
	comment.Mentions = append([]string(nil), comment.Mentions...)
	s.comments[comment.IllnessCaseID] = append(s.comments[comment.IllnessCaseID], comment)
	return nil
}

func (s *Store) ListComments(ctx context.Context, illnessCaseID string) ([]domain.Comment, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := append([]domain.Comment(nil), s.comments[illnessCaseID]...)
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
	s.activities[activity.ArchiveID] = append(s.activities[activity.ArchiveID], activity)
	return nil
}

func (s *Store) ListActivities(ctx context.Context, archiveID string) ([]domain.Activity, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]domain.Activity(nil), s.activities[archiveID]...), nil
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
