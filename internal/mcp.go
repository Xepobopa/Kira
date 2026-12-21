package internal

import (
	"context"
	"encoding/json"
	"kira/internal/api"
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Explicit schema is needed because SDK inference does not support recursive Go types.
const taskJSONSchema = `{
	"type":"object",
	"properties":{
		"uuid":{"type":"string"},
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
	"required":["uuid","title","description","created_at","deadline","parent_uuid","importance","status","done_at","children"]
}`

var taskOutputSchema = json.RawMessage(`{"type":"object","$ref":"#/$defs/task","$defs":{"task":` + taskJSONSchema + `}}`)
var listTasksOutputSchema = json.RawMessage(`{"type":"object","properties":{"tasks":{"type":"array","items":{"$ref":"#/$defs/task"}}},"required":["tasks"],"$defs":{"task":` + taskJSONSchema + `}}`)

func newMCPHandler(tasks *TasksService, notes *NotesService, food *FoodService) http.Handler {
	server := mcp.NewServer(&mcp.Implementation{Name: "kira", Version: "0.1.0"}, nil)
	registerMCPTools(server, tasks, notes, food)
	return mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
		return server
	}, &mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true})
}

func registerMCPTools(server *mcp.Server, tasks *TasksService, notes *NotesService, food *FoodService) {
	tools := &mcpTools{tasks: tasks, notes: notes, food: food}
	// ==================== General ====================
	mcp.AddTool(server, &mcp.Tool{Name: "ping", Description: "Returns pong. Used to verify the MCP connection."}, ping)

	// ==================== Tasks ====================
	mcp.AddTool(server, &mcp.Tool{Name: "get_task", Description: "Get a task by UUID, including status, done_at, and all nested children with their own statuses.", OutputSchema: taskOutputSchema}, tools.getTask)
	mcp.AddTool(server, &mcp.Tool{Name: "list_tasks", Description: "List all tasks, including done tasks within their 24-hour retention window, as roots with recursively nested children and each task's status. Use this to find exact task UUIDs; never invent IDs.", OutputSchema: listTasksOutputSchema}, tools.listTasks)
	mcp.AddTool(server, &mcp.Tool{Name: "create_task", Description: "Create a task. Set parent_uuid to create a subtask of an existing task; unfinished subtasks cannot be created under a done parent. Importance is high, normal, or low; default normal. Status is todo, in_progress, or done; default todo (done sets done_at and auto-deletes after 24 hours). Only supply a timed deadline when the user explicitly gives a time and timezone.", OutputSchema: taskOutputSchema}, tools.createTask)
	mcp.AddTool(server, &mcp.Tool{Name: "update_task", Description: "Patch a task by UUID. Omitted fields are preserved. Setting status to done sets done_at (unless already done) and fails if this task has any unfinished child task; done tasks are automatically deleted 24 hours after completion. Setting status to todo or in_progress clears done_at; unfinished tasks cannot be kept or moved under a done parent. Use clear_deadline or clear_parent to remove those values. Changing parent_uuid moves the entire subtree and cycles are rejected. Do not change other fields unless requested.", OutputSchema: taskOutputSchema}, tools.updateTask)
	mcp.AddTool(server, &mcp.Tool{Name: "delete_task", Description: "Permanently delete one task. A task with children is NOT deleted: move or explicitly delete its children first. Never delete children implicitly."}, tools.deleteTask)

	// ==================== Notes ====================
	mcp.AddTool(server, &mcp.Tool{Name: "get_note", Description: "Get one note and its outgoing links. Linked note contents are not expanded; use get_note to follow an edge."}, tools.getNote)
	mcp.AddTool(server, &mcp.Tool{Name: "list_notes", Description: "List all notes with content, topic, subtopic, intent, and outgoing links. Use to find exact UUIDs and relevant saved information; never invent IDs."}, tools.listNotes)
	mcp.AddTool(server, &mcp.Tool{Name: "create_note", Description: "Save original text or a URL. Optional description, topic, subtopic, and intent are free text. Do not invent purchase intent or unseen URL contents. Links target existing notes; subnote points from this note to a child."}, tools.createNote)
	mcp.AddTool(server, &mcp.Tool{Name: "update_note", Description: "Patch a note. Omitted fields are preserved; empty strings clear optional text. A supplied links array REPLACES ALL outgoing edges; [] clears them. Fetch the current note before adding/removing individual edges so other links are preserved. Subnote cycles and self-links are rejected."}, tools.updateNote)
	mcp.AddTool(server, &mcp.Tool{Name: "delete_note", Description: "Permanently delete one note and its incoming/outgoing links. Connected notes, including subnotes, are NOT deleted."}, tools.deleteNote)

	// ==================== Food ====================
	mcp.AddTool(server, &mcp.Tool{Name: "lookup_product_by_barcode", Description: "Look up a barcode in Open Food Facts without saving it. Unknown nutrients are null, not zero. Preserve barcodes as strings."}, tools.lookupProductByBarcode)
	mcp.AddTool(server, &mcp.Tool{Name: "search_food_products", Description: "Search Open Food Facts by text without saving results. Pagination defaults to page 1 and page_size 10. Unknown nutrition stays null; timed_out indicates partial upstream results."}, tools.searchFoodProducts)
	mcp.AddTool(server, &mcp.Tool{Name: "get_product", Description: "Get a saved product by its exact UUID."}, tools.getProduct)
	mcp.AddTool(server, &mcp.Tool{Name: "list_products", Description: "List saved fridge products with UUIDs and nutrition per 100 g. Use real UUIDs; never invent IDs."}, tools.listProducts)
	mcp.AddTool(server, &mcp.Tool{Name: "create_product", Description: "Save a product. Supply title and all four per-100g nutrition values explicitly, including measured zeroes. Unknown values must not become zero. Barcode and source are optional. Lookup results are not saved automatically."}, tools.createProduct)
	mcp.AddTool(server, &mcp.Tool{Name: "update_product", Description: "Patch a saved product. Omitted fields are preserved; zero nutrition is valid. clear_barcode removes the barcode and cannot accompany barcode. Empty source clears it. Does not change diary history or dish nutrition."}, tools.updateProduct)
	mcp.AddTool(server, &mcp.Tool{Name: "delete_product", Description: "Permanently delete a saved product. Rejected while a dish ingredient uses it; change or remove those ingredients first. Diary snapshots are preserved."}, tools.deleteProduct)
	mcp.AddTool(server, &mcp.Tool{Name: "get_dish", Description: "Get a current dish with its ingredient product UUIDs and weights in grams."}, tools.getDish)
	mcp.AddTool(server, &mcp.Tool{Name: "list_dishes", Description: "List current fridge dishes with ingredients and supplied nutrition per 100 g."}, tools.listDishes)
	mcp.AddTool(server, &mcp.Tool{Name: "create_dish", Description: "Atomically save a current dish and optional ingredients [{product_uuid, weight_g}]. Supply title and all four nutrition values per 100 g. Ingredient weights must be positive."}, tools.createDish)
	mcp.AddTool(server, &mcp.Tool{Name: "update_dish", Description: "Atomically patch a dish. Omitted ingredients preserves its list; a supplied list REPLACES ALL ingredients; [] clears it. Fetch the dish before changing one ingredient so others are preserved. Diary snapshots stay unchanged."}, tools.updateDish)
	mcp.AddTool(server, &mcp.Tool{Name: "delete_dish", Description: "Permanently delete a current dish and its ingredient links, never its products or diary snapshots."}, tools.deleteDish)
	mcp.AddTool(server, &mcp.Tool{Name: "get_meal", Description: "Get a recorded meal with eaten weights and independent food-record snapshots. Each item's nutrition contains consumed kcal, protein_g, fat_g, and carbs_g, already scaled to eaten_weight_g; food_record nutrients remain per 100 g. Sum item nutrition for meal totals."}, tools.getMeal)
	mcp.AddTool(server, &mcp.Tool{Name: "list_meals", Description: "List recorded meals and portions. Optional date_from/date_to are inclusive YYYY-MM-DD calendar dates; use the same date for one day. No bounds returns all meals. Each item's nutrition contains consumed kcal, protein_g, fat_g, and carbs_g, already scaled to eaten_weight_g; food_record nutrients remain per 100 g. Sum item nutrition for meal or date-range totals."}, tools.listMeals)
	mcp.AddTool(server, &mcp.Tool{Name: "create_meal", Description: "Atomically create a meal with meal_type, explicit meal_date YYYY-MM-DD, optional notes and items. Each item requires eaten_weight_g and exactly one of product_uuid, dish_uuid, or inline food {title, kcal_per_100g, protein_per_100g, fat_per_100g, carbs_per_100g}. Creates fresh independent snapshots, never source foreign keys. Do not invent dates, times or missing nutrition. Returns portions with consumed nutrition."}, tools.createMeal)
	mcp.AddTool(server, &mcp.Tool{Name: "update_meal", Description: "Patch meal_type, meal_date YYYY-MM-DD, or notes. Omitted fields are preserved; empty notes clears them. Does not replace items; use meal-item tools for portions. Returns portions with consumed nutrition."}, tools.updateMeal)
	mcp.AddTool(server, &mcp.Tool{Name: "delete_meal", Description: "Permanently delete a meal and its portions. Removes only their now-unused snapshots, preserving shared or unrelated records and current fridge foods."}, tools.deleteMeal)
	mcp.AddTool(server, &mcp.Tool{Name: "create_meal_item", Description: "Add a portion to an existing meal. Supply positive eaten_weight_g and exactly one source: product_uuid, dish_uuid, or inline food with title and all four per-100g nutrients. Atomically copies a fresh independent snapshot. Returned nutrition contains consumed kcal, protein_g, fat_g, and carbs_g, already scaled to eaten_weight_g; food_record nutrients remain per 100 g."}, tools.createMealItem)
	mcp.AddTool(server, &mcp.Tool{Name: "update_meal_item", Description: "Patch a portion: eaten_weight_g, destination meal_uuid, or exactly one replacement source (product_uuid, dish_uuid, or inline food). Weight-only edits preserve the snapshot. Food corrections create a fresh snapshot for only this item, never edit shared history. Returned nutrition reflects the updated portion in kcal, protein_g, fat_g, and carbs_g; food_record nutrients remain per 100 g."}, tools.updateMealItem)
	mcp.AddTool(server, &mcp.Tool{Name: "delete_meal_item", Description: "Permanently delete one eaten portion and remove its snapshot only if no other item uses it. Does not delete the meal or fridge foods."}, tools.deleteMealItem)
}

// ==================== General ====================

func ping(_ context.Context, _ *mcp.CallToolRequest, _ PingInput) (*mcp.CallToolResult, PingOutput, error) {
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "pong"}}}, PingOutput{Message: "pong"}, nil
}

// ==================== Tasks ====================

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

// ==================== Notes ====================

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

// ==================== Food ====================

func (t *mcpTools) lookupProductByBarcode(ctx context.Context, _ *mcp.CallToolRequest, in LookupProductByBarcodeInput) (*mcp.CallToolResult, api.Product, error) {
	out, err := t.food.LookupProductByBarcode(ctx, in)
	return nil, out, err
}

func (t *mcpTools) searchFoodProducts(ctx context.Context, _ *mcp.CallToolRequest, in SearchFoodProductsInput) (*mcp.CallToolResult, api.SearchResult, error) {
	out, err := t.food.SearchFoodProducts(ctx, in)
	return nil, out, err
}

func (t *mcpTools) getProduct(ctx context.Context, _ *mcp.CallToolRequest, in GetProductInput) (*mcp.CallToolResult, ProductOutput, error) {
	out, err := t.food.GetProduct(ctx, in)
	return nil, out, err
}

func (t *mcpTools) listProducts(ctx context.Context, _ *mcp.CallToolRequest, in ListProductsInput) (*mcp.CallToolResult, ListProductsOutput, error) {
	out, err := t.food.ListProducts(ctx, in)
	return nil, out, err
}

func (t *mcpTools) createProduct(ctx context.Context, _ *mcp.CallToolRequest, in CreateProductInput) (*mcp.CallToolResult, ProductOutput, error) {
	out, err := t.food.CreateProduct(ctx, in)
	return nil, out, err
}

func (t *mcpTools) updateProduct(ctx context.Context, _ *mcp.CallToolRequest, in UpdateProductInput) (*mcp.CallToolResult, ProductOutput, error) {
	out, err := t.food.UpdateProduct(ctx, in)
	return nil, out, err
}

func (t *mcpTools) deleteProduct(ctx context.Context, _ *mcp.CallToolRequest, in GetProductInput) (*mcp.CallToolResult, DeleteProductOutput, error) {
	out, err := t.food.DeleteProduct(ctx, in)
	return nil, out, err
}

func (t *mcpTools) getDish(ctx context.Context, _ *mcp.CallToolRequest, in GetDishInput) (*mcp.CallToolResult, DishOutput, error) {
	out, err := t.food.GetDish(ctx, in)
	return nil, out, err
}

func (t *mcpTools) listDishes(ctx context.Context, _ *mcp.CallToolRequest, in ListDishesInput) (*mcp.CallToolResult, ListDishesOutput, error) {
	out, err := t.food.ListDishes(ctx, in)
	return nil, out, err
}

func (t *mcpTools) createDish(ctx context.Context, _ *mcp.CallToolRequest, in CreateDishInput) (*mcp.CallToolResult, DishOutput, error) {
	out, err := t.food.CreateDish(ctx, in)
	return nil, out, err
}

func (t *mcpTools) updateDish(ctx context.Context, _ *mcp.CallToolRequest, in UpdateDishInput) (*mcp.CallToolResult, DishOutput, error) {
	out, err := t.food.UpdateDish(ctx, in)
	return nil, out, err
}

func (t *mcpTools) deleteDish(ctx context.Context, _ *mcp.CallToolRequest, in GetDishInput) (*mcp.CallToolResult, DeleteDishOutput, error) {
	out, err := t.food.DeleteDish(ctx, in)
	return nil, out, err
}

func (t *mcpTools) getMeal(ctx context.Context, _ *mcp.CallToolRequest, in GetMealInput) (*mcp.CallToolResult, MealOutput, error) {
	out, err := t.food.GetMeal(ctx, in)
	return nil, out, err
}

func (t *mcpTools) listMeals(ctx context.Context, _ *mcp.CallToolRequest, in ListMealsInput) (*mcp.CallToolResult, ListMealsOutput, error) {
	out, err := t.food.ListMeals(ctx, in)
	return nil, out, err
}

func (t *mcpTools) createMeal(ctx context.Context, _ *mcp.CallToolRequest, in CreateMealInput) (*mcp.CallToolResult, MealOutput, error) {
	out, err := t.food.CreateMeal(ctx, in)
	return nil, out, err
}

func (t *mcpTools) updateMeal(ctx context.Context, _ *mcp.CallToolRequest, in UpdateMealInput) (*mcp.CallToolResult, MealOutput, error) {
	out, err := t.food.UpdateMeal(ctx, in)
	return nil, out, err
}

func (t *mcpTools) deleteMeal(ctx context.Context, _ *mcp.CallToolRequest, in GetMealInput) (*mcp.CallToolResult, DeleteMealOutput, error) {
	out, err := t.food.DeleteMeal(ctx, in)
	return nil, out, err
}

func (t *mcpTools) createMealItem(ctx context.Context, _ *mcp.CallToolRequest, in CreateMealItemInput) (*mcp.CallToolResult, MealItemOutput, error) {
	out, err := t.food.CreateMealItem(ctx, in)
	return nil, out, err
}

func (t *mcpTools) updateMealItem(ctx context.Context, _ *mcp.CallToolRequest, in UpdateMealItemInput) (*mcp.CallToolResult, MealItemOutput, error) {
	out, err := t.food.UpdateMealItem(ctx, in)
	return nil, out, err
}

func (t *mcpTools) deleteMealItem(ctx context.Context, _ *mcp.CallToolRequest, in GetMealItemInput) (*mcp.CallToolResult, DeleteMealItemOutput, error) {
	out, err := t.food.DeleteMealItem(ctx, in)
	return nil, out, err
}
