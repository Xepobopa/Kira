package internal

import (
	"time"

	"github.com/google/uuid"
)

// PingInput has no arguments; ping only checks the MCP connection.
type PingInput struct{}

// PingOutput is the structured result of the ping tool.
type PingOutput struct {
	Message string `json:"message" jsonschema:"Connection check reply"`
}

type Importance string

const (
	ImportanceHigh   Importance = "high"
	ImportanceNormal Importance = "normal"
	ImportanceLow    Importance = "low"
)

type TaskStatus string

const (
	TaskStatusTodo       TaskStatus = "todo"
	TaskStatusInProgress TaskStatus = "in_progress"
	TaskStatusDone       TaskStatus = "done"
)

type User struct {
	UUID           uuid.UUID `json:"uuid" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TelegramUserID int64     `json:"telegram_user_id" gorm:"not null;uniqueIndex"`
}

type Task struct {
	UUID        uuid.UUID  `json:"uuid" gorm:"type:uuid;primaryKey;default:gen_random_uuid();uniqueIndex:idx_task_owner_uuid,priority:2"`
	UserUUID    uuid.UUID  `json:"user_uuid" gorm:"type:uuid;not null;uniqueIndex:idx_task_owner_uuid,priority:1"`
	Title       string     `json:"title" gorm:"not null"`
	Description string     `json:"description" gorm:"not null"`
	CreatedAt   time.Time  `json:"created_at" gorm:"not null;autoCreateTime"`
	Deadline    *time.Time `json:"deadline" gorm:"type:timestamptz"`
	ParentUUID  *uuid.UUID `json:"parent_uuid" gorm:"type:uuid;index;check:task_not_own_parent,parent_uuid IS NULL OR parent_uuid <> uuid"`
	Importance  Importance `json:"importance" gorm:"not null;default:normal;check:task_importance,importance IN ('high','normal','low')"`
	Status      TaskStatus `json:"status" gorm:"not null;default:todo;check:task_status,status IN ('todo','in_progress','done')"`

	User   *User `json:"-" gorm:"foreignKey:UserUUID;references:UUID;constraint:OnUpdate:RESTRICT,OnDelete:RESTRICT"`
	Parent *Task `json:"-" gorm:"foreignKey:UserUUID,ParentUUID;references:UserUUID,UUID;constraint:OnUpdate:RESTRICT,OnDelete:RESTRICT"`
}

// TaskInput contains the fields used to create a task.
type TaskInput struct {
	Title       string
	Description string
	Deadline    *time.Time
	ParentUUID  *uuid.UUID
	Importance  Importance
	Status      TaskStatus
}

// TaskPatch preserves omitted fields. Clear flags explicitly remove nullable values.
type TaskPatch struct {
	Title         *string
	Description   *string
	Deadline      *time.Time
	ClearDeadline bool
	ParentUUID    *uuid.UUID
	ClearParent   bool
	Importance    *Importance
	Status        *TaskStatus
}

// Note stores original content and user-owned classification without AI inference.
type Note struct {
	UUID             uuid.UUID  `json:"uuid" gorm:"type:uuid;primaryKey;default:gen_random_uuid();uniqueIndex:idx_note_owner_uuid,priority:2"`
	UserUUID         uuid.UUID  `json:"user_uuid" gorm:"type:uuid;not null;uniqueIndex:idx_note_owner_uuid,priority:1"`
	FullContent      string     `json:"full_content" gorm:"not null"`
	ShortDescription string     `json:"short_description" gorm:"not null"`
	Topic            string     `json:"topic" gorm:"not null"`
	Subtopic         string     `json:"subtopic" gorm:"not null"`
	Intent           string     `json:"intent" gorm:"not null"`
	User             *User      `json:"-" gorm:"foreignKey:UserUUID;references:UUID;constraint:OnUpdate:RESTRICT,OnDelete:RESTRICT"`
	Links            []NoteLink `json:"links" gorm:"foreignKey:UserUUID,NoteUUID;references:UserUUID,UUID"`
}

type NoteLinkKind string

const (
	NoteLinkRelated NoteLinkKind = "related"
	// A subnote link points from the containing note to its child.
	NoteLinkSubnote NoteLinkKind = "subnote"
)

// NoteLink is an outgoing typed edge; related edges may cycle, subnote edges may not.
type NoteLink struct {
	UserUUID       uuid.UUID    `json:"user_uuid" gorm:"type:uuid;primaryKey"`
	NoteUUID       uuid.UUID    `json:"note_uuid" gorm:"type:uuid;primaryKey;check:note_link_not_self,note_uuid <> target_note_uuid"`
	TargetNoteUUID uuid.UUID    `json:"target_note_uuid" gorm:"type:uuid;primaryKey"`
	Kind           NoteLinkKind `json:"kind" gorm:"primaryKey;check:note_link_kind,kind IN ('related','subnote')"`
	Source         *Note        `json:"-" gorm:"foreignKey:UserUUID,NoteUUID;references:UserUUID,UUID;constraint:OnUpdate:RESTRICT,OnDelete:CASCADE"`
	Target         *Note        `json:"-" gorm:"foreignKey:UserUUID,TargetNoteUUID;references:UserUUID,UUID;constraint:OnUpdate:RESTRICT,OnDelete:CASCADE"`
}

type NoteLinkInput struct {
	TargetNoteUUID uuid.UUID
	Kind           NoteLinkKind
}

type NoteInput struct {
	FullContent      string
	ShortDescription string
	Topic            string
	Subtopic         string
	Intent           string
	Links            []NoteLinkInput
}

// NotePatch preserves nil fields. A non-nil empty Links slice removes outgoing links.
type NotePatch struct {
	FullContent      *string
	ShortDescription *string
	Topic            *string
	Subtopic         *string
	Intent           *string
	Links            []NoteLinkInput
}

type GetUserInput struct {
	TGUserID int64 `json:"tg_user_id" jsonschema:"Telegram user ID of the stored user"`
}

type GetUserOutput struct {
	UUID     string `json:"uuid"`
	TGUserID int64  `json:"tg_user_id"`
}

type GetTaskInput struct {
	TGUserID int64  `json:"tg_user_id"`
	TaskUUID string `json:"task_uuid" jsonschema:"UUID of the task belonging to this user"`
}

type ListTasksInput struct {
	TGUserID int64 `json:"tg_user_id"`
}

type CreateTaskInput struct {
	TGUserID    int64   `json:"tg_user_id"`
	Title       string  `json:"title"`
	Description string  `json:"description,omitempty"`
	Deadline    *string `json:"deadline,omitempty" jsonschema:"RFC3339 timestamp with explicit timezone offset; omit for no deadline"`
	ParentUUID  *string `json:"parent_uuid,omitempty" jsonschema:"UUID of a parent owned by the same user; omit for a root task"`
	Importance  string  `json:"importance,omitempty" jsonschema:"high, normal, or low; defaults to normal"`
	Status      *string `json:"status,omitempty" jsonschema:"todo, in_progress, or done; defaults to todo when omitted"`
}

type UpdateTaskInput struct {
	TGUserID      int64   `json:"tg_user_id"`
	TaskUUID      string  `json:"task_uuid"`
	Title         *string `json:"title,omitempty"`
	Description   *string `json:"description,omitempty" jsonschema:"Omit to preserve; empty string clears the description"`
	Deadline      *string `json:"deadline,omitempty" jsonschema:"RFC3339 timestamp with explicit timezone offset; omit to preserve"`
	ClearDeadline bool    `json:"clear_deadline,omitempty" jsonschema:"Remove the deadline; cannot be combined with deadline"`
	ParentUUID    *string `json:"parent_uuid,omitempty" jsonschema:"Move under this same-user parent; omit to preserve"`
	ClearParent   bool    `json:"clear_parent,omitempty" jsonschema:"Detach into a root task; cannot be combined with parent_uuid"`
	Importance    *string `json:"importance,omitempty" jsonschema:"high, normal, or low; omit to preserve"`
	Status        *string `json:"status,omitempty" jsonschema:"todo, in_progress, or done; omit to preserve; changes only this task"`
}

type TaskOutput struct {
	UUID        string       `json:"uuid"`
	UserUUID    string       `json:"user_uuid"`
	Title       string       `json:"title"`
	Description string       `json:"description"`
	CreatedAt   string       `json:"created_at"`
	Deadline    *string      `json:"deadline"`
	ParentUUID  *string      `json:"parent_uuid"`
	Importance  string       `json:"importance"`
	Status      string       `json:"status"`
	Children    []TaskOutput `json:"children"`
}

type ListTasksOutput struct {
	Tasks []TaskOutput `json:"tasks" jsonschema:"Root tasks with recursively nested children"`
}

type DeleteTaskOutput struct {
	TaskUUID string `json:"task_uuid"`
	Deleted  bool   `json:"deleted"`
}

type GetNoteInput struct {
	TGUserID int64  `json:"tg_user_id"`
	NoteUUID string `json:"note_uuid" jsonschema:"UUID of a note owned by this user"`
}

type ListNotesInput struct {
	TGUserID int64 `json:"tg_user_id"`
}

type NoteLinkArgument struct {
	TargetNoteUUID string       `json:"target_note_uuid"`
	Kind           NoteLinkKind `json:"kind" jsonschema:"related or subnote; subnote points from this note to its child"`
}

type CreateNoteInput struct {
	TGUserID         int64              `json:"tg_user_id"`
	FullContent      string             `json:"full_content" jsonschema:"Original text or URL; must not be blank"`
	ShortDescription string             `json:"short_description,omitempty"`
	Topic            string             `json:"topic,omitempty"`
	Subtopic         string             `json:"subtopic,omitempty"`
	Intent           string             `json:"intent,omitempty" jsonschema:"User intent when known; do not infer a purchase commitment from interest alone"`
	Links            []NoteLinkArgument `json:"links,omitempty"`
}

type UpdateNoteInput struct {
	TGUserID         int64              `json:"tg_user_id"`
	NoteUUID         string             `json:"note_uuid"`
	FullContent      *string            `json:"full_content,omitempty" jsonschema:"Omit to preserve; must not be blank when supplied"`
	ShortDescription *string            `json:"short_description,omitempty" jsonschema:"Omit to preserve; empty string clears"`
	Topic            *string            `json:"topic,omitempty"`
	Subtopic         *string            `json:"subtopic,omitempty"`
	Intent           *string            `json:"intent,omitempty"`
	Links            []NoteLinkArgument `json:"links,omitempty" jsonschema:"Omit to preserve outgoing links; supplied array replaces all; empty array clears"`
}

type NoteOutput struct {
	UUID             string             `json:"uuid"`
	UserUUID         string             `json:"user_uuid"`
	FullContent      string             `json:"full_content"`
	ShortDescription string             `json:"short_description"`
	Topic            string             `json:"topic"`
	Subtopic         string             `json:"subtopic"`
	Intent           string             `json:"intent"`
	Links            []NoteLinkArgument `json:"links" jsonschema:"Outgoing edges only; connected notes are not expanded"`
}

type ListNotesOutput struct {
	Notes []NoteOutput `json:"notes" jsonschema:"All user-owned notes with outgoing links"`
}

type DeleteNoteOutput struct {
	NoteUUID string `json:"note_uuid"`
	Deleted  bool   `json:"deleted"`
}

type mcpTools struct {
	users *UsersService
	tasks *TasksService
	notes *NotesService
}
