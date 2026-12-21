package internal

import (
	"context"
	"errors"
	"strings"

	"kira/internal/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// NotesService validates and coordinates note operations.
type NotesService struct {
	db *database.Info
}

// NewNotesService uses the Info persistence service.
func NewNotesService(db *database.Info) *NotesService {
	return &NotesService{db: db}
}

// Get returns one note and its outgoing edges without expanding other notes.
func (s *NotesService) Get(ctx context.Context, in GetNoteInput) (NoteOutput, error) {
	id, err := parseNoteUUID(in.NoteUUID)
	if err != nil {
		return NoteOutput{}, err
	}
	note, err := s.db.GetNote(ctx, id)
	if err != nil {
		return NoteOutput{}, err
	}
	return noteOutput(note), nil
}

// List returns all notes, each with outgoing edges.
func (s *NotesService) List(ctx context.Context) (ListNotesOutput, error) {
	notes, err := s.db.ListNotes(ctx)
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
	if strings.TrimSpace(in.FullContent) == "" {
		return NoteOutput{}, errors.New("full_content must not be blank")
	}
	links, err := parseNoteLinks(in.Links)
	if err != nil {
		return NoteOutput{}, err
	}
	note, err := s.db.CreateNote(ctx, database.NoteInput{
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
	note, err := s.db.UpdateNote(ctx, id, database.NotePatch{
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
	id, err := parseNoteUUID(in.NoteUUID)
	if err != nil {
		return DeleteNoteOutput{}, err
	}
	if err := s.db.DeleteNote(ctx, id); err != nil {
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
func parseNoteLinks(in []NoteLinkArgument) ([]database.NoteLinkInput, error) {
	if in == nil {
		return nil, nil
	}
	links := make([]database.NoteLinkInput, len(in))
	for i := range in {
		id, err := parseNoteUUID(in[i].TargetNoteUUID)
		if err != nil {
			return nil, err
		}
		if in[i].Kind != database.NoteLinkRelated && in[i].Kind != database.NoteLinkSubnote {
			return nil, errors.New("link kind must be related or subnote")
		}
		links[i] = database.NoteLinkInput{TargetNoteUUID: id, Kind: in[i].Kind}
	}
	return links, nil
}

// noteLinkError explains foreign-key failures without exposing database internals.
func noteLinkError(err error) error {
	if errors.Is(err, gorm.ErrForeignKeyViolated) {
		return errors.New("links must reference existing notes")
	}
	return err
}

// noteOutput emits stable string identifiers and an empty array for unlinked notes.
func noteOutput(note *database.Note) NoteOutput {
	out := NoteOutput{UUID: note.UUID.String(),
		FullContent: note.FullContent, ShortDescription: note.ShortDescription,
		Topic: note.Topic, Subtopic: note.Subtopic, Intent: note.Intent,
		Links: make([]NoteLinkArgument, len(note.Links))}
	for i := range note.Links {
		out.Links[i] = NoteLinkArgument{TargetNoteUUID: note.Links[i].TargetNoteUUID.String(), Kind: note.Links[i].Kind}
	}
	return out
}
