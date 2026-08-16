package sqlite

import "time"

type UserModel struct {
	ID           string `gorm:"primaryKey;type:uuid"`
	Email        string `gorm:"uniqueIndex;not null"`
	PasswordHash string `gorm:"not null"`
	DisplayName  string `gorm:"not null"`
	AvatarURL    string
	Role         string `gorm:"not null;index"`
	Status       string `gorm:"not null;index"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type ArchiveModel struct {
	ID        string `gorm:"primaryKey;type:uuid"`
	Name      string `gorm:"not null"`
	OwnerID   string `gorm:"type:uuid;not null;index"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

type MembershipModel struct {
	ArchiveID string `gorm:"primaryKey;type:uuid"`
	UserID      string `gorm:"primaryKey;type:uuid"`
	Role        string `gorm:"not null;index"`
	Status      string `gorm:"not null;index"`
	JoinedAt    time.Time
}

type IllnessCaseModel struct {
	ID          string `gorm:"primaryKey;type:uuid"`
	ArchiveID string `gorm:"type:uuid;not null;index:idx_illnessCases_archive_status"`
	Title       string `gorm:"not null"`
	Body        string `gorm:"type:text"`
	Type        string `gorm:"index"`
	Visibility  string `gorm:"not null;index"`
	Status      string `gorm:"not null;index:idx_illnessCases_archive_status"`
	Priority    int
	Tags        []string `gorm:"serializer:json"`
	CreatorID   string   `gorm:"type:uuid;not null;index"`
	AssigneeID  string   `gorm:"type:uuid;index"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time `gorm:"index"`
}

type AuditModel struct {
	ID          string `gorm:"primaryKey;type:uuid"`
	ActorID     string `gorm:"type:uuid;index"`
	ArchiveID string `gorm:"type:uuid;index"`
	Action      string `gorm:"not null;index"`
	TargetType  string `gorm:"not null"`
	TargetID    string `gorm:"index"`
	RequestID   string `gorm:"index"`
	CreatedAt   time.Time
}

type InvitationModel struct {
	ID          string `gorm:"primaryKey;type:uuid"`
	ArchiveID string `gorm:"type:uuid;not null;index"`
	Email       string `gorm:"not null;index"`
	Role        string `gorm:"not null"`
	InvitedBy   string `gorm:"type:uuid;not null"`
	Status      string `gorm:"not null;index"`
	ExpiresAt   time.Time
	CreatedAt   time.Time
}

type CommentModel struct {
	ID        string    `gorm:"primaryKey;type:uuid"`
	IllnessCaseID    string    `gorm:"type:uuid;not null;index"`
	AuthorID  string    `gorm:"type:uuid;not null;index"`
	Body      string    `gorm:"type:text;not null"`
	Mentions  []string  `gorm:"serializer:json"`
	CreatedAt time.Time `gorm:"index"`
}

type ActivityModel struct {
	ID          string         `gorm:"primaryKey;type:uuid"`
	ArchiveID string         `gorm:"type:uuid;not null;index"`
	ActorID     string         `gorm:"type:uuid;not null;index"`
	IllnessCaseID      string         `gorm:"type:uuid;index"`
	Kind        string         `gorm:"not null;index"`
	Metadata    map[string]any `gorm:"serializer:json"`
	CreatedAt   time.Time      `gorm:"index"`
}

type RefreshTokenModel struct {
	Hash      string    `gorm:"primaryKey;size:64"`
	UserID    string    `gorm:"type:uuid;not null;index"`
	FamilyID  string    `gorm:"type:uuid;not null;index"`
	ExpiresAt time.Time `gorm:"index"`
	UsedAt    *time.Time
	RevokedAt *time.Time
}

type IdempotencyModel struct {
	Scope     string `gorm:"primaryKey;size:512"`
	Value     string
	State     string `gorm:"not null;index"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (UserModel) TableName() string         { return "users" }
func (ArchiveModel) TableName() string    { return "archives" }
func (MembershipModel) TableName() string   { return "membership_models" }
func (IllnessCaseModel) TableName() string         { return "illnessCases" }
func (AuditModel) TableName() string        { return "audit_events" }
func (InvitationModel) TableName() string   { return "invitations" }
func (CommentModel) TableName() string      { return "comments" }
func (ActivityModel) TableName() string     { return "activities" }
func (RefreshTokenModel) TableName() string { return "refresh_tokens" }
func (IdempotencyModel) TableName() string  { return "idempotency_keys" }
