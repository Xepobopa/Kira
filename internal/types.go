package internal

import "kira/internal/database"

// PingInput has no arguments; ping only checks the MCP connection.
type PingInput struct{}

// PingOutput is the structured result of the ping tool.
type PingOutput struct {
	Message string `json:"message" jsonschema:"Connection check reply"`
}

type GetTaskInput struct {
	TaskUUID string `json:"task_uuid" jsonschema:"UUID of the task"`
}

type ListTasksInput struct{}

type CreateTaskInput struct {
	Title       string  `json:"title"`
	Description string  `json:"description,omitempty"`
	Deadline    *string `json:"deadline,omitempty" jsonschema:"RFC3339 timestamp with explicit timezone offset; omit for no deadline"`
	ParentUUID  *string `json:"parent_uuid,omitempty" jsonschema:"UUID of an existing parent task; omit for a root task"`
	Importance  string  `json:"importance,omitempty" jsonschema:"high, normal, or low; defaults to normal"`
	Status      *string `json:"status,omitempty" jsonschema:"todo, in_progress, or done; defaults to todo when omitted"`
}

type UpdateTaskInput struct {
	TaskUUID      string  `json:"task_uuid"`
	Title         *string `json:"title,omitempty"`
	Description   *string `json:"description,omitempty" jsonschema:"Omit to preserve; empty string clears the description"`
	Deadline      *string `json:"deadline,omitempty" jsonschema:"RFC3339 timestamp with explicit timezone offset; omit to preserve"`
	ClearDeadline bool    `json:"clear_deadline,omitempty" jsonschema:"Remove the deadline; cannot be combined with deadline"`
	ParentUUID    *string `json:"parent_uuid,omitempty" jsonschema:"Move under this parent; omit to preserve"`
	ClearParent   bool    `json:"clear_parent,omitempty" jsonschema:"Detach into a root task; cannot be combined with parent_uuid"`
	Importance    *string `json:"importance,omitempty" jsonschema:"high, normal, or low; omit to preserve"`
	Status        *string `json:"status,omitempty" jsonschema:"todo, in_progress, or done; omit to preserve; changes only this task"`
}

type TaskOutput struct {
	UUID        string       `json:"uuid"`
	Title       string       `json:"title"`
	Description string       `json:"description"`
	CreatedAt   string       `json:"created_at"`
	Deadline    *string      `json:"deadline"`
	ParentUUID  *string      `json:"parent_uuid"`
	Importance  string       `json:"importance"`
	Status      string       `json:"status"`
	DoneAt      *string      `json:"done_at"`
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
	NoteUUID string `json:"note_uuid" jsonschema:"UUID of the note"`
}

type ListNotesInput struct{}

type NoteLinkArgument struct {
	TargetNoteUUID string                `json:"target_note_uuid"`
	Kind           database.NoteLinkKind `json:"kind" jsonschema:"related or subnote; subnote points from this note to its child"`
}

type CreateNoteInput struct {
	FullContent      string             `json:"full_content" jsonschema:"Original text or URL; must not be blank"`
	ShortDescription string             `json:"short_description,omitempty"`
	Topic            string             `json:"topic,omitempty"`
	Subtopic         string             `json:"subtopic,omitempty"`
	Intent           string             `json:"intent,omitempty" jsonschema:"User intent when known; do not infer a purchase commitment from interest alone"`
	Links            []NoteLinkArgument `json:"links,omitempty"`
}

type UpdateNoteInput struct {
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
	FullContent      string             `json:"full_content"`
	ShortDescription string             `json:"short_description"`
	Topic            string             `json:"topic"`
	Subtopic         string             `json:"subtopic"`
	Intent           string             `json:"intent"`
	Links            []NoteLinkArgument `json:"links" jsonschema:"Outgoing edges only; connected notes are not expanded"`
}

type ListNotesOutput struct {
	Notes []NoteOutput `json:"notes" jsonschema:"All notes with outgoing links"`
}

type DeleteNoteOutput struct {
	NoteUUID string `json:"note_uuid"`
	Deleted  bool   `json:"deleted"`
}

type mcpTools struct {
	tasks *TasksService
	notes *NotesService
	food  *FoodService
}

// ==================== Food ====================

type LookupProductByBarcodeInput struct {
	Barcode string `json:"barcode"`
}

type SearchFoodProductsInput struct {
	Text     string `json:"text"`
	Page     int    `json:"page,omitempty" jsonschema:"Page number starting at 1; default 1"`
	PageSize int    `json:"page_size,omitempty" jsonschema:"Results per page; default 10"`
}

// Pointers distinguish required measured zeroes from omitted/unknown nutrition.
type FoodNutritionInput struct {
	KcalPer100g    *float64 `json:"kcal_per_100g"`
	ProteinPer100g *float64 `json:"protein_per_100g"`
	FatPer100g     *float64 `json:"fat_per_100g"`
	CarbsPer100g   *float64 `json:"carbs_per_100g"`
}

type FoodNutritionPatch struct {
	KcalPer100g    *float64 `json:"kcal_per_100g,omitempty"`
	ProteinPer100g *float64 `json:"protein_per_100g,omitempty"`
	FatPer100g     *float64 `json:"fat_per_100g,omitempty"`
	CarbsPer100g   *float64 `json:"carbs_per_100g,omitempty"`
}

type FoodNutritionOutput struct {
	KcalPer100g    float64 `json:"kcal_per_100g"`
	ProteinPer100g float64 `json:"protein_per_100g"`
	FatPer100g     float64 `json:"fat_per_100g"`
	CarbsPer100g   float64 `json:"carbs_per_100g"`
}

// FoodNutritionTotalsOutput describes consumed nutrition, not values per 100 g.
type FoodNutritionTotalsOutput struct {
	Kcal     float64 `json:"kcal"`
	ProteinG float64 `json:"protein_g"`
	FatG     float64 `json:"fat_g"`
	CarbsG   float64 `json:"carbs_g"`
}

type CreateProductInput struct {
	Title   string  `json:"title"`
	Barcode *string `json:"barcode,omitempty"`
	Source  string  `json:"source,omitempty"`
	FoodNutritionInput
}

type UpdateProductInput struct {
	ProductUUID  string  `json:"product_uuid"`
	Title        *string `json:"title,omitempty"`
	Barcode      *string `json:"barcode,omitempty"`
	ClearBarcode bool    `json:"clear_barcode,omitempty"`
	Source       *string `json:"source,omitempty"`
	FoodNutritionPatch
}

type ProductOutput struct {
	UUID    string  `json:"uuid"`
	Title   string  `json:"title"`
	Barcode *string `json:"barcode"`
	Source  string  `json:"source"`
	FoodNutritionOutput
}

type DishIngredientArgument struct {
	ProductUUID string  `json:"product_uuid"`
	WeightG     float64 `json:"weight_g"`
}

type CreateDishInput struct {
	Title string `json:"title"`
	FoodNutritionInput
	Ingredients []DishIngredientArgument `json:"ingredients,omitempty"`
}

type UpdateDishInput struct {
	DishUUID string  `json:"dish_uuid"`
	Title    *string `json:"title,omitempty"`
	FoodNutritionPatch
	Ingredients []DishIngredientArgument `json:"ingredients,omitempty" jsonschema:"Omit to preserve; supplied list replaces all ingredients; empty list clears"`
}

type DishIngredientOutput struct {
	UUID        string  `json:"uuid"`
	DishUUID    string  `json:"dish_uuid"`
	ProductUUID string  `json:"product_uuid"`
	WeightG     float64 `json:"weight_g"`
}

type DishOutput struct {
	UUID  string `json:"uuid"`
	Title string `json:"title"`
	FoodNutritionOutput
	Ingredients []DishIngredientOutput `json:"ingredients"`
}

type InlineFoodInput struct {
	Title string `json:"title"`
	FoodNutritionInput
}

// These are transient snapshot sources, not persistent meal-item foreign keys.
type MealFoodArgument struct {
	ProductUUID *string          `json:"product_uuid,omitempty"`
	DishUUID    *string          `json:"dish_uuid,omitempty"`
	Food        *InlineFoodInput `json:"food,omitempty"`
}

type MealItemArgument struct {
	MealFoodArgument
	EatenWeightG float64 `json:"eaten_weight_g"`
}

type CreateMealInput struct {
	MealType string             `json:"meal_type"`
	MealDate string             `json:"meal_date" jsonschema:"Calendar date YYYY-MM-DD; do not invent a time"`
	Notes    string             `json:"notes,omitempty"`
	Items    []MealItemArgument `json:"items,omitempty"`
}

type UpdateMealInput struct {
	MealUUID string  `json:"meal_uuid"`
	MealType *string `json:"meal_type,omitempty"`
	MealDate *string `json:"meal_date,omitempty" jsonschema:"Calendar date YYYY-MM-DD; omit to preserve"`
	Notes    *string `json:"notes,omitempty" jsonschema:"Omit to preserve; empty string clears"`
}

type ListMealsInput struct {
	DateFrom *string `json:"date_from,omitempty" jsonschema:"Inclusive YYYY-MM-DD lower bound"`
	DateTo   *string `json:"date_to,omitempty" jsonschema:"Inclusive YYYY-MM-DD upper bound"`
}

type CreateMealItemInput struct {
	MealUUID string `json:"meal_uuid"`
	MealItemArgument
}

type UpdateMealItemInput struct {
	MealItemUUID string   `json:"meal_item_uuid"`
	MealUUID     *string  `json:"meal_uuid,omitempty"`
	EatenWeightG *float64 `json:"eaten_weight_g,omitempty"`
	MealFoodArgument
}

type FoodRecordOutput struct {
	UUID  string `json:"uuid"`
	Title string `json:"title"`
	FoodNutritionOutput
}

type MealItemOutput struct {
	UUID           string                    `json:"uuid"`
	MealUUID       string                    `json:"meal_uuid"`
	FoodRecordUUID string                    `json:"food_record_uuid"`
	EatenWeightG   float64                   `json:"eaten_weight_g"`
	Nutrition      FoodNutritionTotalsOutput `json:"nutrition" jsonschema:"Consumed nutrients for eaten_weight_g: kcal and grams of protein, fat, and carbs; already scaled, not per 100 g"`
	FoodRecord     FoodRecordOutput          `json:"food_record" jsonschema:"Independent food snapshot with nutrition per 100 g"`
}

type MealOutput struct {
	UUID      string           `json:"uuid"`
	MealType  string           `json:"meal_type"`
	MealDate  string           `json:"meal_date"`
	Notes     string           `json:"notes"`
	CreatedAt string           `json:"created_at"`
	Items     []MealItemOutput `json:"items"`
}

type GetProductInput struct {
	ProductUUID string `json:"product_uuid"`
}

type DeleteProductOutput struct {
	ProductUUID string `json:"product_uuid"`
	Deleted     bool   `json:"deleted"`
}

type GetDishInput struct {
	DishUUID string `json:"dish_uuid"`
}

type DeleteDishOutput struct {
	DishUUID string `json:"dish_uuid"`
	Deleted  bool   `json:"deleted"`
}

type GetMealInput struct {
	MealUUID string `json:"meal_uuid"`
}

type DeleteMealOutput struct {
	MealUUID string `json:"meal_uuid"`
	Deleted  bool   `json:"deleted"`
}

type GetMealItemInput struct {
	MealItemUUID string `json:"meal_item_uuid"`
}

type DeleteMealItemOutput struct {
	MealItemUUID string `json:"meal_item_uuid"`
	Deleted      bool   `json:"deleted"`
}

type ListProductsInput struct{}

type ListProductsOutput struct {
	Products []ProductOutput `json:"products"`
}

type ListDishesInput struct{}

type ListDishesOutput struct {
	Dishes []DishOutput `json:"dishes"`
}

type ListMealsOutput struct {
	Meals []MealOutput `json:"meals"`
}
