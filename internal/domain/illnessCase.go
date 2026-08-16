package domain

import "time"

type IllnessCaseVisibility string

const (
	VisibilityPublic    IllnessCaseVisibility = "public"
	VisibilityArchive IllnessCaseVisibility = "archive"
	VisibilityPrivate   IllnessCaseVisibility = "private"
)

type IllnessCaseStatus string

const (
	IllnessCaseDraft     IllnessCaseStatus = "draft"
	IllnessCasePublished IllnessCaseStatus = "published"
	IllnessCaseArchived  IllnessCaseStatus = "archived"
)

type IllnessCase struct {
	ID          string         `json:"id"`
	ArchiveID string         `json:"archive_id"`
	Title       string         `json:"title"`
	Body        string         `json:"body"`
	Type        string         `json:"type"`
	Visibility  IllnessCaseVisibility `json:"visibility"`
	Status      IllnessCaseStatus     `json:"status"`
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
	IllnessCaseID    string    `json:"illnessCase_id"`
	AuthorID  string    `json:"author_id"`
	Body      string    `json:"body"`
	Mentions  []string  `json:"mentions"`
	CreatedAt time.Time `json:"created_at"`
}

func (c IllnessCase) CanTransition(to IllnessCaseStatus) bool {
	switch c.Status {
	case IllnessCaseDraft:
		return to == IllnessCasePublished || to == IllnessCaseArchived
	case IllnessCasePublished:
		return to == IllnessCaseArchived || to == IllnessCaseDraft
	case IllnessCaseArchived:
		return to == IllnessCaseDraft
	default:
		return false
	}
}

func CanViewIllnessCase(actor User, illnessCase IllnessCase, member *Membership) bool {
	if actor.Status != UserActive || illnessCase.DeletedAt != nil {
		return false
	}
	if actor.Role == PlatformAdmin {
		return true
	}
	if illnessCase.CreatorID == actor.ID || illnessCase.AssigneeID == actor.ID {
		return true
	}
	switch illnessCase.Visibility {
	case VisibilityPublic:
		return illnessCase.Status == IllnessCasePublished
	case VisibilityArchive:
		return member != nil && member.Status == MembershipActive
	case VisibilityPrivate:
		return member != nil && member.Status == MembershipActive
	default:
		return false
	}
}

func CanEditIllnessCase(actor User, illnessCase IllnessCase, member *Membership) bool {
	if actor.Role == PlatformAdmin || actor.ID == illnessCase.CreatorID {
		return true
	}
	return member != nil && member.Status == MembershipActive && (member.Role == RoleOwner || member.Role == RoleAdmin)
}
