package internal

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Database owns the PostgreSQL connection pool. CRUD errors preserve gorm.ErrRecordNotFound.
type Database struct {
	db *gorm.DB
}

func OpenDatabase(ctx context.Context, databaseURL string) (*Database, error) {
	db, err := gorm.Open(postgres.Open(databaseURL), &gorm.Config{
		DisableAutomaticPing: true,
		TranslateError:       true,
		Logger:               logger.Default.LogMode(logger.Silent),
		// Create foreign keys explicitly after all referenced tables exist.
		DisableForeignKeyConstraintWhenMigrating: true,
	})
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	pool, err := db.DB()
	if err != nil {
		return nil, err
	}
	if err := pool.PingContext(ctx); err != nil {
		_ = pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	if err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.AutoMigrate(&Task{}, &Note{}, &NoteLink{}); err != nil {
			return err
		}
		if err := ensureForeignKey(tx, "tasks", "fk_tasks_parent", "parent_uuid", "tasks", "RESTRICT"); err != nil {
			return err
		}
		for _, edge := range []struct{ name, column string }{
			{"fk_note_links_source", "note_uuid"},
			{"fk_note_links_target", "target_note_uuid"},
		} {
			if err := ensureForeignKey(tx, "note_links", edge.name, edge.column, "notes", "CASCADE"); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		_ = pool.Close()
		return nil, fmt.Errorf("migrate database: %w", err)
	}
	return &Database{db: db}, nil
}

func (d *Database) Close() error {
	pool, err := d.db.DB()
	if err != nil {
		return err
	}
	return pool.Close()
}

func (d *Database) CreateTask(ctx context.Context, in TaskInput) (*Task, error) {
	var doneAt *time.Time
	if in.Status == TaskStatusDone {
		now := time.Now().UTC().Truncate(time.Microsecond)
		doneAt = &now
	}
	task := Task{
		Title: in.Title, Description: in.Description,
		Deadline: in.Deadline, ParentUUID: in.ParentUUID, Importance: in.Importance,
		Status: in.Status, DoneAt: doneAt,
	}
	if in.ParentUUID == nil {
		err := d.db.WithContext(ctx).Create(&task).Error
		return &task, err
	}
	err := d.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockTaskHierarchy(tx); err != nil {
			return err
		}
		if in.Status != TaskStatusDone {
			if err := ensureAncestorsNotDone(tx, *in.ParentUUID); err != nil {
				return err
			}
		}
		return tx.Create(&task).Error
	})
	return &task, err
}

func (d *Database) GetTask(ctx context.Context, id uuid.UUID) (*Task, error) {
	var task Task
	err := d.db.WithContext(ctx).First(&task, "uuid = ?", id).Error
	return &task, err
}

func (d *Database) ListTasks(ctx context.Context) ([]Task, error) {
	tasks := make([]Task, 0)
	err := d.db.WithContext(ctx).
		Order("created_at, uuid").Find(&tasks).Error
	return tasks, err
}

// UpdateTask atomically patches mutable fields without changing creation time.
func (d *Database) UpdateTask(ctx context.Context, id uuid.UUID, in TaskPatch) (*Task, error) {
	if in.Deadline != nil && in.ClearDeadline || in.ParentUUID != nil && in.ClearParent {
		return nil, errors.New("cannot set and clear the same field")
	}
	var task Task
	err := d.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Serialize reparenting and status checks so concurrent updates stay consistent.
		if err := lockTaskHierarchy(tx); err != nil {
			return err
		}
		if err := tx.First(&task, "uuid = ?", id).Error; err != nil {
			return err
		}
		changes := make(map[string]any)
		if in.Title != nil {
			changes["title"] = *in.Title
		}
		if in.Description != nil {
			changes["description"] = *in.Description
		}
		if in.Deadline != nil || in.ClearDeadline {
			changes["deadline"] = in.Deadline
		}
		if in.ParentUUID != nil || in.ClearParent {
			changes["parent_uuid"] = in.ParentUUID
		}
		if in.Importance != nil {
			changes["importance"] = *in.Importance
		}
		if in.Status != nil {
			changes["status"] = *in.Status
			if *in.Status == TaskStatusDone {
				if task.Status != TaskStatusDone {
					changes["done_at"] = time.Now().UTC().Truncate(time.Microsecond)
				}
			} else {
				changes["done_at"] = nil
			}
		}
		if len(changes) == 0 {
			return errors.New("provide at least one field to update")
		}
		if in.ParentUUID != nil {
			if err := ensureNoParentCycle(tx, id, *in.ParentUUID); err != nil {
				return err
			}
		}
		if in.Status != nil && *in.Status == TaskStatusDone {
			if err := ensureNoUnfinishedDescendants(tx, id); err != nil {
				return err
			}
		}
		nextStatus := task.Status
		if in.Status != nil {
			nextStatus = *in.Status
		}
		nextParentUUID := task.ParentUUID
		if in.ClearParent {
			nextParentUUID = nil
		} else if in.ParentUUID != nil {
			nextParentUUID = in.ParentUUID
		}
		if nextStatus != TaskStatusDone && nextParentUUID != nil {
			if err := ensureAncestorsNotDone(tx, *nextParentUUID); err != nil {
				return err
			}
		}
		if err := tx.Model(&Task{}).Where("uuid = ?", id).Updates(changes).Error; err != nil {
			return err
		}
		// Scan into a fresh value so SQL NULLs cannot retain pre-update pointers.
		task = Task{}
		return tx.First(&task, "uuid = ?", id).Error
	})
	return &task, err
}

// DeleteExpiredDoneTasks removes done tasks completed on or before cutoff,
// deleting leaf tasks iteratively so completed hierarchies satisfy RESTRICT FKs.
func (d *Database) DeleteExpiredDoneTasks(ctx context.Context, cutoff time.Time) (int64, error) {
	var totalDeleted int64
	err := d.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for {
			res := tx.Exec(`
				DELETE FROM tasks t
				WHERE t.status = ?
				  AND t.done_at IS NOT NULL
				  AND t.done_at <= ?
				  AND NOT EXISTS (
					SELECT 1 FROM tasks child
					WHERE child.parent_uuid = t.uuid
				  )`, TaskStatusDone, cutoff)
			if res.Error != nil {
				return res.Error
			}
			totalDeleted += res.RowsAffected
			if res.RowsAffected == 0 {
				return nil
			}
		}
	})
	return totalDeleted, err
}

func lockTaskHierarchy(tx *gorm.DB) error {
	return tx.Exec("SELECT pg_advisory_xact_lock(718492602)").Error
}

func ensureNoParentCycle(tx *gorm.DB, taskID, parentID uuid.UUID) error {
	var count int64
	if err := tx.Raw(`WITH RECURSIVE ancestors AS (
		SELECT uuid, parent_uuid FROM tasks WHERE uuid = ?
		UNION
		SELECT t.uuid, t.parent_uuid FROM tasks t JOIN ancestors a ON t.uuid = a.parent_uuid
	) SELECT count(*) FROM ancestors WHERE uuid = ?`, parentID, taskID).Scan(&count).Error; err != nil {
		return err
	}
	if count != 0 {
		return errors.New("task parent would create a cycle")
	}
	return nil
}

func ensureNoUnfinishedDescendants(tx *gorm.DB, taskID uuid.UUID) error {
	var unfinished int64
	if err := tx.Raw(`WITH RECURSIVE descendants AS (
		SELECT uuid, status FROM tasks WHERE parent_uuid = ?
		UNION
		SELECT t.uuid, t.status FROM tasks t JOIN descendants d ON t.parent_uuid = d.uuid
	) SELECT count(*) FROM descendants WHERE status <> ?`, taskID, TaskStatusDone).Scan(&unfinished).Error; err != nil {
		return err
	}
	if unfinished > 0 {
		return errors.New("cannot mark task done: this task has unfinished child tasks")
	}
	return nil
}

func ensureAncestorsNotDone(tx *gorm.DB, parentID uuid.UUID) error {
	var doneAncestors int64
	if err := tx.Raw(`WITH RECURSIVE ancestors AS (
		SELECT uuid, parent_uuid, status FROM tasks WHERE uuid = ?
		UNION
		SELECT t.uuid, t.parent_uuid, t.status FROM tasks t JOIN ancestors a ON t.uuid = a.parent_uuid
	) SELECT count(*) FROM ancestors WHERE status = ?`, parentID, TaskStatusDone).Scan(&doneAncestors).Error; err != nil {
		return err
	}
	if doneAncestors > 0 {
		return errors.New("parent task is done; reopen the parent before adding or keeping unfinished child tasks")
	}
	return nil
}

func (d *Database) DeleteTask(ctx context.Context, id uuid.UUID) error {
	return requireRow(d.db.WithContext(ctx).Where("uuid = ?", id).Delete(&Task{}))
}

// CreateNote saves a note and its outgoing links atomically.
func (d *Database) CreateNote(ctx context.Context, in NoteInput) (*Note, error) {
	note := Note{
		FullContent: in.FullContent, ShortDescription: in.ShortDescription,
		Topic: in.Topic, Subtopic: in.Subtopic, Intent: in.Intent,
	}
	err := d.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&note).Error; err != nil {
			return err
		}
		return replaceNoteLinks(tx, note.UUID, in.Links)
	})
	if err != nil {
		return nil, err
	}
	return d.GetNote(ctx, note.UUID)
}

// GetNote returns a note with its outgoing links, not expanded content.
func (d *Database) GetNote(ctx context.Context, id uuid.UUID) (*Note, error) {
	var note Note
	err := noteQuery(d.db.WithContext(ctx)).First(&note, "uuid = ?", id).Error
	return &note, err
}

// ListNotes returns all notes with deterministic outgoing links.
func (d *Database) ListNotes(ctx context.Context) ([]Note, error) {
	notes := make([]Note, 0)
	err := noteQuery(d.db.WithContext(ctx)).Order("uuid").Find(&notes).Error
	return notes, err
}

// UpdateNote patches supplied fields and optionally replaces all outgoing links.
func (d *Database) UpdateNote(ctx context.Context, id uuid.UUID, in NotePatch) (*Note, error) {
	changes := make(map[string]any)
	for column, value := range map[string]*string{
		"full_content": in.FullContent, "short_description": in.ShortDescription,
		"topic": in.Topic, "subtopic": in.Subtopic, "intent": in.Intent,
	} {
		if value != nil {
			changes[column] = *value
		}
	}
	if len(changes) == 0 && in.Links == nil {
		return nil, errors.New("provide at least one field to update")
	}
	err := d.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var note Note
		if err := tx.First(&note, "uuid = ?", id).Error; err != nil {
			return err
		}
		if len(changes) != 0 {
			if err := tx.Model(&Note{}).Where("uuid = ?", id).Updates(changes).Error; err != nil {
				return err
			}
		}
		if in.Links != nil {
			return replaceNoteLinks(tx, id, in.Links)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return d.GetNote(ctx, id)
}

// DeleteNote removes only this note; incident edges cascade, connected notes survive.
func (d *Database) DeleteNote(ctx context.Context, id uuid.UUID) error {
	return requireRow(d.db.WithContext(ctx).Where("uuid = ?", id).Delete(&Note{}))
}

func noteQuery(tx *gorm.DB) *gorm.DB {
	return tx.Preload("Links", func(tx *gorm.DB) *gorm.DB {
		return tx.Order("target_note_uuid, kind")
	})
}

// replaceNoteLinks runs inside a transaction; failed replacements roll back.
func replaceNoteLinks(tx *gorm.DB, id uuid.UUID, links []NoteLinkInput) error {
	if err := tx.Where("note_uuid = ?", id).Delete(&NoteLink{}).Error; err != nil {
		return err
	}
	for _, link := range links {
		if link.Kind == NoteLinkSubnote {
			var cycle bool
			if err := tx.Raw(`WITH RECURSIVE descendants AS (
				SELECT ?::uuid AS uuid
				UNION
				SELECT l.target_note_uuid FROM note_links l
				JOIN descendants d ON l.note_uuid = d.uuid
				WHERE l.kind = 'subnote'
			) SELECT EXISTS(SELECT 1 FROM descendants WHERE uuid = ?)`,
				link.TargetNoteUUID, id).Scan(&cycle).Error; err != nil {
				return err
			}
			if cycle {
				return errors.New("subnote link would create a cycle")
			}
		}
		edge := NoteLink{NoteUUID: id, TargetNoteUUID: link.TargetNoteUUID, Kind: link.Kind}
		if err := tx.Create(&edge).Error; err != nil {
			return err
		}
	}
	return nil
}

func requireRow(result *gorm.DB) error {
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// ensureForeignKey bypasses ambiguous GORM inverse associations by naming the
// actual table and column. Arguments are internal schema constants, not input.
func ensureForeignKey(tx *gorm.DB, table, name, column, target, onDelete string) error {
	if tx.Migrator().HasConstraint(table, name) {
		return nil
	}
	return tx.Exec(fmt.Sprintf("ALTER TABLE %s ADD CONSTRAINT %s FOREIGN KEY (%s) REFERENCES %s(uuid) ON UPDATE RESTRICT ON DELETE %s", table, name, column, target, onDelete)).Error
}
