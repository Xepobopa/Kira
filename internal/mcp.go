package internal

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Explicit schema is needed because SDK inference does not support recursive Go types.
const taskJSONSchema = `{
	"type":"object",
	"properties":{
		"uuid":{"type":"string"},
		"user_uuid":{"type":"string"},
		"title":{"type":"string"},
		"description":{"type":"string"},
		"created_at":{"type":"string"},
		"deadline":{"type":["string","null"]},
		"parent_uuid":{"type":["string","null"]},
		"importance":{"type":"string","enum":["high","normal","low"]},
		"status":{"type":"string","enum":["todo","in_progress","done"]},
		"done_at":{"type":["string","null"]},
		"children":{"type":"array","items":{"$ref":"#/$defs/task"}}
	},
	"required":["uuid","user_uuid","title","description","created_at","deadline","parent_uuid","importance","status","done_at","children"]
}`

var taskOutputSchema = json.RawMessage(`{"type":"object","$ref":"#/$defs/task","$defs":{"task":` + taskJSONSchema + `}}`)
var listTasksOutputSchema = json.RawMessage(`{"type":"object","properties":{"tasks":{"type":"array","items":{"$ref":"#/$defs/task"}}},"required":["tasks"],"$defs":{"task":` + taskJSONSchema + `}}`)

func newMCPHandler(users *UsersService, tasks *TasksService, notes *NotesService) http.Handler {
	server := mcp.NewServer(&mcp.Implementation{Name: "kira", Version: "0.1.0"}, nil)
	registerMCPTools(server, users, tasks, notes)
	return mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
		return server
	}, &mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true})
}

func registerMCPTools(server *mcp.Server, users *UsersService, tasks *TasksService, notes *NotesService) {
	tools := &mcpTools{users: users, tasks: tasks, notes: notes}
	mcp.AddTool(server, &mcp.Tool{Name: "ping", Description: "Returns pong. Used to verify the MCP connection."}, ping)
	mcp.AddTool(server, &mcp.Tool{Name: "get_user", Description: "Look up the configured owner user. Takes no arguments and does not create users."}, tools.getUser)
	mcp.AddTool(server, &mcp.Tool{Name: "get_task", Description: "Get a task by UUID, including status, done_at, and all nested children with their own statuses.", OutputSchema: taskOutputSchema}, tools.getTask)
	mcp.AddTool(server, &mcp.Tool{Name: "list_tasks", Description: "List all tasks, including done tasks within their 24-hour retention window, as roots with recursively nested children and each task's status. Use this to find exact task UUIDs; never invent IDs.", OutputSchema: listTasksOutputSchema}, tools.listTasks)
	mcp.AddTool(server, &mcp.Tool{Name: "create_task", Description: "Create a task. Set parent_uuid to create a subtask of an existing task; unfinished subtasks cannot be created under a done parent. Importance is high, normal, or low; default normal. Status is todo, in_progress, or done; default todo (done sets done_at and auto-deletes after 24 hours). Only supply a timed deadline when the user explicitly gives a time and timezone.", OutputSchema: taskOutputSchema}, tools.createTask)
	mcp.AddTool(server, &mcp.Tool{Name: "update_task", Description: "Patch a task by UUID. Omitted fields are preserved. Setting status to done sets done_at (unless already done) and fails if this task has any unfinished child task; done tasks are automatically deleted 24 hours after completion. Setting status to todo or in_progress clears done_at; unfinished tasks cannot be kept or moved under a done parent. Use clear_deadline or clear_parent to remove those values. Changing parent_uuid moves the entire subtree and cycles are rejected. Do not change other fields unless requested.", OutputSchema: taskOutputSchema}, tools.updateTask)
	mcp.AddTool(server, &mcp.Tool{Name: "delete_task", Description: "Permanently delete one task. A task with children is NOT deleted: move or explicitly delete its children first. Never delete children implicitly."}, tools.deleteTask)
	mcp.AddTool(server, &mcp.Tool{Name: "get_note", Description: "Get one note and its outgoing links. Linked note contents are not expanded; use get_note to follow an edge."}, tools.getNote)
	mcp.AddTool(server, &mcp.Tool{Name: "list_notes", Description: "List all notes with content, topic, subtopic, intent, and outgoing links. Use to find exact UUIDs and relevant saved information; never invent IDs."}, tools.listNotes)
	mcp.AddTool(server, &mcp.Tool{Name: "create_note", Description: "Save original text or a URL. Optional description, topic, subtopic, and intent are free text. Do not invent purchase intent or unseen URL contents. Links target existing notes; subnote points from this note to a child."}, tools.createNote)
	mcp.AddTool(server, &mcp.Tool{Name: "update_note", Description: "Patch a note. Omitted fields are preserved; empty strings clear optional text. A supplied links array REPLACES ALL outgoing edges; [] clears them. Fetch the current note before adding/removing individual edges so other links are preserved. Subnote cycles and self-links are rejected."}, tools.updateNote)
	mcp.AddTool(server, &mcp.Tool{Name: "delete_note", Description: "Permanently delete one note and its incoming/outgoing links. Connected notes, including subnotes, are NOT deleted."}, tools.deleteNote)
}

func ping(_ context.Context, _ *mcp.CallToolRequest, _ PingInput) (*mcp.CallToolResult, PingOutput, error) {
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "pong"}}}, PingOutput{Message: "pong"}, nil
}

func (t *mcpTools) getUser(ctx context.Context, _ *mcp.CallToolRequest, _ GetUserInput) (*mcp.CallToolResult, GetUserOutput, error) {
	user, err := t.users.GetOwner(ctx)
	if err != nil {
		return nil, GetUserOutput{}, err
	}
	return nil, GetUserOutput{UUID: user.UUID.String(), TGUserID: user.TelegramUserID}, nil
}

func (t *mcpTools) getTask(ctx context.Context, _ *mcp.CallToolRequest, in GetTaskInput) (*mcp.CallToolResult, TaskOutput, error) {
	out, err := t.tasks.Get(ctx, in)
	return nil, out, err
}

func (t *mcpTools) listTasks(ctx context.Context, _ *mcp.CallToolRequest, _ ListTasksInput) (*mcp.CallToolResult, ListTasksOutput, error) {
	out, err := t.tasks.List(ctx)
	return nil, out, err
}

func (t *mcpTools) createTask(ctx context.Context, _ *mcp.CallToolRequest, in CreateTaskInput) (*mcp.CallToolResult, TaskOutput, error) {
	out, err := t.tasks.Create(ctx, in)
	return nil, out, err
}

func (t *mcpTools) updateTask(ctx context.Context, _ *mcp.CallToolRequest, in UpdateTaskInput) (*mcp.CallToolResult, TaskOutput, error) {
	out, err := t.tasks.Update(ctx, in)
	return nil, out, err
}

func (t *mcpTools) deleteTask(ctx context.Context, _ *mcp.CallToolRequest, in GetTaskInput) (*mcp.CallToolResult, DeleteTaskOutput, error) {
	out, err := t.tasks.Delete(ctx, in)
	return nil, out, err
}

func (t *mcpTools) getNote(ctx context.Context, _ *mcp.CallToolRequest, in GetNoteInput) (*mcp.CallToolResult, NoteOutput, error) {
	out, err := t.notes.Get(ctx, in)
	return nil, out, err
}

func (t *mcpTools) listNotes(ctx context.Context, _ *mcp.CallToolRequest, _ ListNotesInput) (*mcp.CallToolResult, ListNotesOutput, error) {
	out, err := t.notes.List(ctx)
	return nil, out, err
}

func (t *mcpTools) createNote(ctx context.Context, _ *mcp.CallToolRequest, in CreateNoteInput) (*mcp.CallToolResult, NoteOutput, error) {
	out, err := t.notes.Create(ctx, in)
	return nil, out, err
}

func (t *mcpTools) updateNote(ctx context.Context, _ *mcp.CallToolRequest, in UpdateNoteInput) (*mcp.CallToolResult, NoteOutput, error) {
	out, err := t.notes.Update(ctx, in)
	return nil, out, err
}

func (t *mcpTools) deleteNote(ctx context.Context, _ *mcp.CallToolRequest, in GetNoteInput) (*mcp.CallToolResult, DeleteNoteOutput, error) {
	out, err := t.notes.Delete(ctx, in)
	return nil, out, err
}
