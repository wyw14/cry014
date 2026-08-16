package application

import (
	"context"
	"time"

	"github.com/wyw14/cry014/internal/domain"
)

type Repository interface {
	CreateUser(context.Context, domain.User) error
	UpdateUser(context.Context, domain.User) error
	UserByID(context.Context, string) (domain.User, error)
	UserByEmail(context.Context, string) (domain.User, error)
	ListUsers(context.Context) ([]domain.User, error)

	CreateArchive(context.Context, domain.Archive) error
	UpdateArchive(context.Context, domain.Archive) error
	ArchiveByID(context.Context, string) (domain.Archive, error)
	ListArchives(context.Context) ([]domain.Archive, error)
	UpsertMembership(context.Context, domain.Membership) error
	Membership(context.Context, string, string) (domain.Membership, error)
	ListMemberships(context.Context, string) ([]domain.Membership, error)
	TransferOwnership(context.Context, string, string, string) error

	CreateInvitation(context.Context, domain.Invitation) error
	InvitationByID(context.Context, string) (domain.Invitation, error)
	UpdateInvitation(context.Context, domain.Invitation) error
	ListInvitations(context.Context, string) ([]domain.Invitation, error)

	CreateIllnessCase(context.Context, domain.IllnessCase) error
	UpdateIllnessCase(context.Context, domain.IllnessCase) error
	IllnessCaseByID(context.Context, string) (domain.IllnessCase, error)
	ListIllnessCases(context.Context, string) ([]domain.IllnessCase, error)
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
	Status   domain.IllnessCaseStatus
	From     *time.Time
	To       *time.Time
	Page     int
	PageSize int
	Sort     string
}
