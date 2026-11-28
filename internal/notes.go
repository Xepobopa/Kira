package internal

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// NotesService validates and coordinates note operations for existing Telegram users.
type NotesService struct {
	db    *Database
	users *UsersService
}

// NewNotesService uses the shared database and Telegram user lookup service.
func NewNotesService(db *Database, users *UsersService) *NotesService {
	return &NotesService{db: db, users: users}
}

// Get returns one user-owned note and its outgoing edges without expanding other notes.
func (s *NotesService) Get(ctx context.Context, in GetNoteInput) (NoteOutput, error) {
	user, err := s.users.GetByTelegramID(ctx, in.TGUserID)
	if err != nil {
		return NoteOutput{}, err
	}
	id, err := parseNoteUUID(in.NoteUUID)
	if err != nil {
		return NoteOutput{}, err
	}
	note, err := s.db.GetNote(ctx, user.UUID, id)
	if err != nil {
		return NoteOutput{}, err
	}
	return noteOutput(note), nil
}

// List returns all notes owned by a Telegram user, each with outgoing edges.
func (s *NotesService) List(ctx context.Context, tgID int64) (ListNotesOutput, error) {
	user, err := s.users.GetByTelegramID(ctx, tgID)
	if err != nil {
		return ListNotesOutput{}, err
	}
	notes, err := s.db.ListNotes(ctx, user.UUID)
	if err != nil {
		return ListNotesOutput{}, err
	}
	out := ListNotesOutput{Notes: make([]NoteOutput, len(notes))}
	for i := range notes {
		out.Notes[i] = noteOutput(&notes[i])
	}
	return out, nil
}

// Create saves original content, optional free-text classification, and outgoing edges.
func (s *NotesService) Create(ctx context.Context, in CreateNoteInput) (NoteOutput, error) {
	user, err := s.users.GetByTelegramID(ctx, in.TGUserID)
	if err != nil {
		return NoteOutput{}, err
	}
	if strings.TrimSpace(in.FullContent) == "" {
		return NoteOutput{}, errors.New("full_content must not be blank")
	}
	links, err := parseNoteLinks(in.Links)
	if err != nil {
		return NoteOutput{}, err
	}
	note, err := s.db.CreateNote(ctx, user.UUID, NoteInput{
		FullContent: in.FullContent, ShortDescription: in.ShortDescription,
		Topic: in.Topic, Subtopic: in.Subtopic, Intent: in.Intent, Links: links,
	})
	if err != nil {
		return NoteOutput{}, noteLinkError(err)
	}
	return noteOutput(note), nil
}

// Update preserves omitted fields; a supplied links list replaces all outgoing edges.
func (s *NotesService) Update(ctx context.Context, in UpdateNoteInput) (NoteOutput, error) {
	user, err := s.users.GetByTelegramID(ctx, in.TGUserID)
	if err != nil {
		return NoteOutput{}, err
	}
	id, err := parseNoteUUID(in.NoteUUID)
	if err != nil {
		return NoteOutput{}, err
	}
	if in.FullContent != nil && strings.TrimSpace(*in.FullContent) == "" {
		return NoteOutput{}, errors.New("full_content must not be blank")
	}
	links, err := parseNoteLinks(in.Links)
	if err != nil {
		return NoteOutput{}, err
	}
	note, err := s.db.UpdateNote(ctx, user.UUID, id, NotePatch{
		FullContent: in.FullContent, ShortDescription: in.ShortDescription,
		Topic: in.Topic, Subtopic: in.Subtopic, Intent: in.Intent, Links: links,
	})
	if err != nil {
		return NoteOutput{}, noteLinkError(err)
	}
	return noteOutput(note), nil
}

// Delete removes one note and its incident edges, never connected notes.
func (s *NotesService) Delete(ctx context.Context, in GetNoteInput) (DeleteNoteOutput, error) {
	user, err := s.users.GetByTelegramID(ctx, in.TGUserID)
	if err != nil {
		return DeleteNoteOutput{}, err
	}
	id, err := parseNoteUUID(in.NoteUUID)
	if err != nil {
		return DeleteNoteOutput{}, err
	}
	if err := s.db.DeleteNote(ctx, user.UUID, id); err != nil {
		return DeleteNoteOutput{}, err
	}
	return DeleteNoteOutput{NoteUUID: id.String(), Deleted: true}, nil
}

// parseNoteUUID rejects malformed and all-zero note identifiers.
func parseNoteUUID(value string) (uuid.UUID, error) {
	id, err := uuid.Parse(value)
	if err != nil || id == uuid.Nil {
		return uuid.Nil, errors.New("note UUID must be a nonzero UUID")
	}
	return id, nil
}

// parseNoteLinks preserves nil versus empty arrays for patch replacement semantics.
func parseNoteLinks(in []NoteLinkArgument) ([]NoteLinkInput, error) {
	if in == nil {
		return nil, nil
	}
	links := make([]NoteLinkInput, len(in))
	for i := range in {
		id, err := parseNoteUUID(in[i].TargetNoteUUID)
		if err != nil {
			return nil, err
		}
		if in[i].Kind != NoteLinkRelated && in[i].Kind != NoteLinkSubnote {
			return nil, errors.New("link kind must be related or subnote")
		}
		links[i] = NoteLinkInput{TargetNoteUUID: id, Kind: in[i].Kind}
	}
	return links, nil
}

// noteLinkError explains foreign-key failures without exposing database internals.
func noteLinkError(err error) error {
	if errors.Is(err, gorm.ErrForeignKeyViolated) {
		return errors.New("links must reference existing notes owned by this user")
	}
	return err
}

// noteOutput emits stable string identifiers and an empty array for unlinked notes.
func noteOutput(note *Note) NoteOutput {
	out := NoteOutput{UUID: note.UUID.String(), UserUUID: note.UserUUID.String(),
		FullContent: note.FullContent, ShortDescription: note.ShortDescription,
		Topic: note.Topic, Subtopic: note.Subtopic, Intent: note.Intent,
		Links: make([]NoteLinkArgument, len(note.Links))}
	for i := range note.Links {
		out.Links[i] = NoteLinkArgument{TargetNoteUUID: note.Links[i].TargetNoteUUID.String(), Kind: note.Links[i].Kind}
	}
	return out
}
