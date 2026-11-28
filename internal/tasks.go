package internal

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// TasksService coordinates user-scoped task operations and assembles task hierarchies.
type TasksService struct {
	db    *Database
	users *UsersService
}

// NewTasksService creates a task service using the shared database and user lookup service.
func NewTasksService(db *Database, users *UsersService) *TasksService {
	return &TasksService{db: db, users: users}
}

// Get returns a task owned by the specified Telegram user, including all descendants.
func (s *TasksService) Get(ctx context.Context, in GetTaskInput) (TaskOutput, error) {
	user, err := s.users.GetByTelegramID(ctx, in.TGUserID)
	if err != nil {
		return TaskOutput{}, err
	}
	id, err := parseTaskUUID(in.TaskUUID)
	if err != nil {
		return TaskOutput{}, err
	}
	task, err := s.db.GetTask(ctx, user.UUID, id)
	if err != nil {
		return TaskOutput{}, err
	}
	return s.taskOutput(ctx, task)
}

// List returns the user's root tasks with recursively nested children.
// Child tasks are not duplicated at the top level.
func (s *TasksService) List(ctx context.Context, tgID int64) (ListTasksOutput, error) {
	user, err := s.users.GetByTelegramID(ctx, tgID)
	if err != nil {
		return ListTasksOutput{}, err
	}
	tasks, err := s.db.ListTasks(ctx, user.UUID)
	if err != nil {
		return ListTasksOutput{}, err
	}
	children := indexChildren(tasks)
	out := ListTasksOutput{Tasks: make([]TaskOutput, 0, len(children[uuid.Nil]))}
	for _, root := range children[uuid.Nil] {
		out.Tasks = append(out.Tasks, taskOutput(root, children))
	}
	return out, nil
}

// Create validates and saves a root task or subtask for an existing user.
// Omitted importance and status default to normal and todo; optional deadlines and parents remain unset.
func (s *TasksService) Create(ctx context.Context, in CreateTaskInput) (TaskOutput, error) {
	user, err := s.users.GetByTelegramID(ctx, in.TGUserID)
	if err != nil {
		return TaskOutput{}, err
	}
	if strings.TrimSpace(in.Title) == "" {
		return TaskOutput{}, errors.New("title must not be blank")
	}
	deadline, parent, err := parseTaskFields(in.Deadline, in.ParentUUID)
	if err != nil {
		return TaskOutput{}, err
	}
	importance := Importance(in.Importance)
	if importance == "" {
		importance = ImportanceNormal
	}
	if err := validateImportance(importance); err != nil {
		return TaskOutput{}, err
	}
	status := TaskStatusTodo
	if in.Status != nil {
		status = TaskStatus(*in.Status)
	}
	if err := validateTaskStatus(status); err != nil {
		return TaskOutput{}, err
	}
	task, err := s.db.CreateTask(ctx, user.UUID, TaskInput{
		Title: in.Title, Description: in.Description, Deadline: deadline, ParentUUID: parent, Importance: importance,
		Status: status,
	})
	if err != nil {
		return TaskOutput{}, parentError(err)
	}
	return taskOutput(task, nil), nil
}

// Update patches only supplied fields and returns the updated task with its descendants.
// Clear flags remove nullable values; changing the parent moves the entire subtree.
// The database rejects conflicting set/clear operations and parent cycles atomically.
func (s *TasksService) Update(ctx context.Context, in UpdateTaskInput) (TaskOutput, error) {
	user, err := s.users.GetByTelegramID(ctx, in.TGUserID)
	if err != nil {
		return TaskOutput{}, err
	}
	id, err := parseTaskUUID(in.TaskUUID)
	if err != nil {
		return TaskOutput{}, err
	}
	if in.Title != nil && strings.TrimSpace(*in.Title) == "" {
		return TaskOutput{}, errors.New("title must not be blank")
	}
	deadline, parent, err := parseTaskFields(in.Deadline, in.ParentUUID)
	if err != nil {
		return TaskOutput{}, err
	}
	patch := TaskPatch{Title: in.Title, Description: in.Description, Deadline: deadline,
		ParentUUID: parent, ClearDeadline: in.ClearDeadline, ClearParent: in.ClearParent}
	if in.Importance != nil {
		importance := Importance(*in.Importance)
		if err := validateImportance(importance); err != nil {
			return TaskOutput{}, err
		}
		patch.Importance = &importance
	}
	if in.Status != nil {
		status := TaskStatus(*in.Status)
		if err := validateTaskStatus(status); err != nil {
			return TaskOutput{}, err
		}
		patch.Status = &status
	}
	task, err := s.db.UpdateTask(ctx, user.UUID, id, patch)
	if err != nil {
		return TaskOutput{}, parentError(err)
	}
	return s.taskOutput(ctx, task)
}

// Delete permanently removes one user-owned task.
// Tasks with children must have those children moved or deleted first; deletion never cascades.
func (s *TasksService) Delete(ctx context.Context, in GetTaskInput) (DeleteTaskOutput, error) {
	user, err := s.users.GetByTelegramID(ctx, in.TGUserID)
	if err != nil {
		return DeleteTaskOutput{}, err
	}
	id, err := parseTaskUUID(in.TaskUUID)
	if err != nil {
		return DeleteTaskOutput{}, err
	}
	if err := s.db.DeleteTask(ctx, user.UUID, id); err != nil {
		if errors.Is(err, gorm.ErrForeignKeyViolated) {
			err = errors.New("task has children; move or explicitly delete them first")
		}
		return DeleteTaskOutput{}, err
	}
	return DeleteTaskOutput{TaskUUID: id.String(), Deleted: true}, nil
}

// parseTaskUUID parses a task identifier and rejects malformed or all-zero UUIDs.
func parseTaskUUID(value string) (uuid.UUID, error) {
	id, err := uuid.Parse(value)
	if err != nil || id == uuid.Nil {
		return uuid.Nil, errors.New("task UUID must be a nonzero UUID")
	}
	return id, nil
}

// parseTaskFields parses optional RFC3339 deadlines and parent UUIDs.
// Nil inputs remain unset; date-only deadlines are rejected rather than assigned a time.
func parseTaskFields(deadline, parent *string) (*time.Time, *uuid.UUID, error) {
	var due *time.Time
	if deadline != nil {
		value, err := time.Parse(time.RFC3339Nano, *deadline)
		if err != nil {
			return nil, nil, errors.New("deadline must be an RFC3339 timestamp with a timezone offset")
		}
		due = &value
	}
	var parentID *uuid.UUID
	if parent != nil {
		value, err := parseTaskUUID(*parent)
		if err != nil {
			return nil, nil, fmt.Errorf("parent_uuid: %w", err)
		}
		parentID = &value
	}
	return due, parentID, nil
}

// validateImportance accepts only high, normal, and low importance.
func validateImportance(value Importance) error {
	if value != ImportanceHigh && value != ImportanceNormal && value != ImportanceLow {
		return errors.New("importance must be high, normal, or low")
	}
	return nil
}

// validateTaskStatus rejects unknown statuses without changing any related task.
func validateTaskStatus(value TaskStatus) error {
	if value != TaskStatusTodo && value != TaskStatusInProgress && value != TaskStatusDone {
		return errors.New("status must be todo, in_progress, or done")
	}
	return nil
}

// parentError translates foreign-key failures into a parent ownership/existence error.
// Other database errors pass through unchanged.
func parentError(err error) error {
	if errors.Is(err, gorm.ErrForeignKeyViolated) {
		return errors.New("parent_uuid must reference an existing task owned by this user")
	}
	return err
}

// taskOutput loads the user's tasks and builds the selected task's complete subtree.
func (s *TasksService) taskOutput(ctx context.Context, task *Task) (TaskOutput, error) {
	tasks, err := s.db.ListTasks(ctx, task.UserUUID)
	if err != nil {
		return TaskOutput{}, err
	}
	return taskOutput(task, indexChildren(tasks)), nil
}

// indexChildren groups tasks by parent UUID, using uuid.Nil for root tasks.
// Entries point into the supplied slice and retain its task ordering.
func indexChildren(tasks []Task) map[uuid.UUID][]*Task {
	children := make(map[uuid.UUID][]*Task)
	for i := range tasks {
		task := &tasks[i]
		parent := uuid.Nil
		if task.ParentUUID != nil {
			parent = *task.ParentUUID
		}
		children[parent] = append(children[parent], task)
	}
	return children
}

// taskOutput converts a stored task and its indexed descendants into a nested response.
// Leaf tasks have an empty children array; absent deadlines and parents remain nil.
func taskOutput(task *Task, children map[uuid.UUID][]*Task) TaskOutput {
	out := TaskOutput{
		UUID: task.UUID.String(), UserUUID: task.UserUUID.String(), Title: task.Title,
		Description: task.Description, CreatedAt: task.CreatedAt.Format(time.RFC3339Nano),
		Importance: string(task.Importance), Children: make([]TaskOutput, 0, len(children[task.UUID])),
		Status: string(task.Status),
	}
	if task.Deadline != nil {
		value := task.Deadline.Format(time.RFC3339Nano)
		out.Deadline = &value
	}
	if task.ParentUUID != nil {
		value := task.ParentUUID.String()
		out.ParentUUID = &value
	}
	for _, child := range children[task.UUID] {
		out.Children = append(out.Children, taskOutput(child, children))
	}
	return out
}
