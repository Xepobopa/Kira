package database

import (
	"time"

	"github.com/google/uuid"
)

// Info types.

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

type Task struct {
	UUID        uuid.UUID  `json:"uuid" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Title       string     `json:"title" gorm:"not null"`
	Description string     `json:"description" gorm:"not null"`
	CreatedAt   time.Time  `json:"created_at" gorm:"not null;autoCreateTime"`
	Deadline    *time.Time `json:"deadline" gorm:"type:timestamptz"`
	ParentUUID  *uuid.UUID `json:"parent_uuid" gorm:"type:uuid;index;check:task_not_own_parent,parent_uuid IS NULL OR parent_uuid <> uuid"`
	Importance  Importance `json:"importance" gorm:"not null;default:normal;check:task_importance,importance IN ('high','normal','low')"`
	Status      TaskStatus `json:"status" gorm:"not null;default:todo;check:task_status,status IN ('todo','in_progress','done')"`
	DoneAt      *time.Time `json:"done_at" gorm:"type:timestamptz;index;check:task_done_at,(status = 'done') = (done_at IS NOT NULL)"`
	Parent      *Task      `json:"-" gorm:"foreignKey:ParentUUID;references:UUID;constraint:OnUpdate:RESTRICT,OnDelete:RESTRICT"`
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

// Note stores original content and classification without AI inference.
type Note struct {
	UUID             uuid.UUID  `json:"uuid" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	FullContent      string     `json:"full_content" gorm:"not null"`
	ShortDescription string     `json:"short_description" gorm:"not null"`
	Topic            string     `json:"topic" gorm:"not null"`
	Subtopic         string     `json:"subtopic" gorm:"not null"`
	Intent           string     `json:"intent" gorm:"not null"`
	Links            []NoteLink `json:"links" gorm:"foreignKey:NoteUUID;references:UUID"`
}

type NoteLinkKind string

const (
	NoteLinkRelated NoteLinkKind = "related"
	// A subnote link points from the containing note to its child.
	NoteLinkSubnote NoteLinkKind = "subnote"
)

// NoteLink is an outgoing typed edge; related edges may cycle, subnote edges may not.
type NoteLink struct {
	NoteUUID       uuid.UUID    `json:"note_uuid" gorm:"type:uuid;primaryKey;check:note_link_not_self,note_uuid <> target_note_uuid"`
	TargetNoteUUID uuid.UUID    `json:"target_note_uuid" gorm:"type:uuid;primaryKey"`
	Kind           NoteLinkKind `json:"kind" gorm:"primaryKey;check:note_link_kind,kind IN ('related','subnote')"`
	Source         *Note        `json:"-" gorm:"foreignKey:NoteUUID;references:UUID;constraint:OnUpdate:RESTRICT,OnDelete:CASCADE"`
	Target         *Note        `json:"-" gorm:"foreignKey:TargetNoteUUID;references:UUID;constraint:OnUpdate:RESTRICT,OnDelete:CASCADE"`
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

// Food types.

// NutritionPer100g is embedded in current foods and independent diary snapshots.
// PostgreSQL stores decimal values; callers supply all nutrition calculations.
type NutritionPer100g struct {
	KcalPer100g    float64 `json:"kcal_per_100g" gorm:"column:kcal_per_100g;type:numeric(12,3);not null;check:food_nutrition_nonnegative,kcal_per_100g >= 0 AND kcal_per_100g <> 'NaN'::numeric AND protein_per_100g >= 0 AND protein_per_100g <> 'NaN'::numeric AND fat_per_100g >= 0 AND fat_per_100g <> 'NaN'::numeric AND carbs_per_100g >= 0 AND carbs_per_100g <> 'NaN'::numeric"`
	ProteinPer100g float64 `json:"protein_per_100g" gorm:"column:protein_per_100g;type:numeric(12,3);not null"`
	FatPer100g     float64 `json:"fat_per_100g" gorm:"column:fat_per_100g;type:numeric(12,3);not null"`
	CarbsPer100g   float64 `json:"carbs_per_100g" gorm:"column:carbs_per_100g;type:numeric(12,3);not null"`
}

// NutritionPer100gPatch preserves omitted values and permits explicit zeroes.
type NutritionPer100gPatch struct {
	KcalPer100g    *float64
	ProteinPer100g *float64
	FatPer100g     *float64
	CarbsPer100g   *float64
}

type Product struct {
	UUID    uuid.UUID `json:"uuid" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Title   string    `json:"title" gorm:"not null;check:food_title_nonblank,btrim(title) <> ''"`
	Barcode *string   `json:"barcode" gorm:"type:text;index"`
	Source  string    `json:"source" gorm:"not null;default:''"`
	NutritionPer100g
}

type ProductInput struct {
	Title   string
	Barcode *string
	Source  string
	NutritionPer100g
}

type ProductPatch struct {
	Title        *string
	Barcode      *string
	ClearBarcode bool
	Source       *string
	NutritionPer100gPatch
}

// Dish describes current prepared food, not a cooking-batch archive.
type Dish struct {
	UUID        uuid.UUID        `json:"uuid" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Title       string           `json:"title" gorm:"not null;check:food_title_nonblank,btrim(title) <> ''"`
	Ingredients []DishIngredient `json:"ingredients" gorm:"foreignKey:DishUUID;references:UUID"`
	NutritionPer100g
}

// DishIngredientSpec belongs to the dish being created or patched.
type DishIngredientSpec struct {
	ProductUUID uuid.UUID
	WeightG     float64
}

type DishInput struct {
	Title       string
	Ingredients []DishIngredientSpec
	NutritionPer100g
}

type DishPatch struct {
	Title       *string
	Ingredients []DishIngredientSpec
	NutritionPer100gPatch
}

type DishIngredient struct {
	UUID        uuid.UUID `json:"uuid" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	DishUUID    uuid.UUID `json:"dish_uuid" gorm:"type:uuid;not null;index"`
	ProductUUID uuid.UUID `json:"product_uuid" gorm:"type:uuid;not null;index"`
	WeightG     float64   `json:"weight_g" gorm:"type:numeric(12,3);not null;check:ingredient_weight_positive,weight_g > 0 AND weight_g <> 'NaN'::numeric"`
}

type DishIngredientInput struct {
	DishUUID    uuid.UUID
	ProductUUID uuid.UUID
	WeightG     float64
}

type DishIngredientPatch struct {
	DishUUID    *uuid.UUID
	ProductUUID *uuid.UUID
	WeightG     *float64
}

// FoodRecord has no source foreign key: changing/deleting fridge entries cannot
// change diary history.
type FoodRecord struct {
	UUID  uuid.UUID `json:"uuid" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Title string    `json:"title" gorm:"not null;check:food_title_nonblank,btrim(title) <> ''"`
	NutritionPer100g
}

type FoodRecordInput struct {
	Title string
	NutritionPer100g
}

type FoodRecordPatch struct {
	Title *string
	NutritionPer100gPatch
}

type Meal struct {
	UUID      uuid.UUID  `json:"uuid" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	MealType  string     `json:"meal_type" gorm:"not null;check:meal_type_nonblank,btrim(meal_type) <> ''"`
	MealDate  time.Time  `json:"meal_date" gorm:"type:date;not null;index"`
	Notes     string     `json:"notes" gorm:"not null;default:''"`
	CreatedAt time.Time  `json:"created_at" gorm:"not null;autoCreateTime"`
	Items     []MealItem `json:"items" gorm:"foreignKey:MealUUID;references:UUID"`
}

// MealDate is a calendar date, not the timestamp at which the entry was saved.
type MealInput struct {
	MealType string
	MealDate time.Time
	Notes    string
	Items    []MealItemSpec
}

type MealPatch struct {
	MealType *string
	MealDate *time.Time
	Notes    *string
}

type MealFilter struct {
	DateFrom *time.Time
	DateTo   *time.Time
}

// FoodSnapshotInput is transient: source UUIDs are never stored on a portion.
// Exactly one source must be supplied.
type FoodSnapshotInput struct {
	ProductUUID *uuid.UUID
	DishUUID    *uuid.UUID
	Food        *FoodRecordInput
}

type MealItemSpec struct {
	FoodSnapshotInput
	EatenWeightG float64
}

type MealItem struct {
	UUID           uuid.UUID   `json:"uuid" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	MealUUID       uuid.UUID   `json:"meal_uuid" gorm:"type:uuid;not null;index"`
	FoodRecordUUID uuid.UUID   `json:"food_record_uuid" gorm:"type:uuid;not null;index"`
	EatenWeightG   float64     `json:"eaten_weight_g" gorm:"type:numeric(12,3);not null;check:eaten_weight_positive,eaten_weight_g > 0 AND eaten_weight_g <> 'NaN'::numeric"`
	FoodRecord     *FoodRecord `json:"food_record,omitempty" gorm:"foreignKey:FoodRecordUUID;references:UUID"`
}

type MealItemInput struct {
	MealUUID uuid.UUID
	MealItemSpec
}

type MealItemPatch struct {
	MealUUID     *uuid.UUID
	EatenWeightG *float64
	Snapshot     *FoodSnapshotInput
}
