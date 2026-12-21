package database

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Food persists current fridge entries and independent diary records.
// CRUD stores caller-supplied nutrition.
type Food struct {
	db *gorm.DB
}

func migrateFood(tx *gorm.DB) error {
	if err := tx.AutoMigrate(&Product{}, &Dish{}, &DishIngredient{}, &FoodRecord{}, &Meal{}, &MealItem{}); err != nil {
		return err
	}
	for _, fk := range []struct{ table, name, column, target, onDelete string }{
		{"dish_ingredients", "fk_dish_ingredients_dish", "dish_uuid", "dishes", "CASCADE"},
		{"dish_ingredients", "fk_dish_ingredients_product", "product_uuid", "products", "RESTRICT"},
		{"meal_items", "fk_meal_items_meal", "meal_uuid", "meals", "CASCADE"},
		{"meal_items", "fk_meal_items_food_record", "food_record_uuid", "food_records", "RESTRICT"},
	} {
		if err := ensureForeignKey(tx, fk.table, fk.name, fk.column, fk.target, fk.onDelete); err != nil {
			return err
		}
	}
	return nil
}

func (d *Food) CreateProduct(ctx context.Context, in ProductInput) (*Product, error) {
	product := Product{Title: in.Title, Barcode: in.Barcode, Source: in.Source,
		NutritionPer100g: in.NutritionPer100g}
	err := d.db.WithContext(ctx).Clauses(clause.Returning{}).Create(&product).Error
	return &product, err
}

func (d *Food) GetProduct(ctx context.Context, id uuid.UUID) (*Product, error) {
	var product Product
	err := d.db.WithContext(ctx).First(&product, "uuid = ?", id).Error
	return &product, err
}

func (d *Food) ListProducts(ctx context.Context) ([]Product, error) {
	products := make([]Product, 0)
	err := d.db.WithContext(ctx).Order("title, uuid").Find(&products).Error
	return products, err
}

func (d *Food) UpdateProduct(ctx context.Context, id uuid.UUID, in ProductPatch) (*Product, error) {
	if in.Barcode != nil && in.ClearBarcode {
		return nil, errors.New("cannot set and clear barcode")
	}
	changes := nutritionChanges(in.NutritionPer100gPatch)
	if in.Title != nil {
		changes["title"] = *in.Title
	}
	if in.Barcode != nil || in.ClearBarcode {
		changes["barcode"] = in.Barcode
	}
	if in.Source != nil {
		changes["source"] = *in.Source
	}
	if len(changes) == 0 {
		return nil, errors.New("provide at least one field to update")
	}
	var product Product
	err := requireRow(d.db.WithContext(ctx).Model(&product).Clauses(clause.Returning{}).
		Where("uuid = ?", id).Updates(changes))
	return &product, err
}

// DeleteProduct rejects products still used by a current dish's ingredients.
func (d *Food) DeleteProduct(ctx context.Context, id uuid.UUID) error {
	return requireRow(d.db.WithContext(ctx).Where("uuid = ?", id).Delete(&Product{}))
}

func (d *Food) CreateDish(ctx context.Context, in DishInput) (*Dish, error) {
	dish := Dish{Title: in.Title, NutritionPer100g: in.NutritionPer100g}
	err := d.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit(clause.Associations).Clauses(clause.Returning{}).Create(&dish).Error; err != nil {
			return err
		}
		if err := replaceDishIngredients(tx, dish.UUID, in.Ingredients); err != nil {
			return err
		}
		return dishQuery(tx).First(&dish, "uuid = ?", dish.UUID).Error
	})
	return &dish, err
}

func (d *Food) GetDish(ctx context.Context, id uuid.UUID) (*Dish, error) {
	var dish Dish
	err := dishQuery(d.db.WithContext(ctx)).First(&dish, "uuid = ?", id).Error
	return &dish, err
}

func (d *Food) ListDishes(ctx context.Context) ([]Dish, error) {
	dishes := make([]Dish, 0)
	err := dishQuery(d.db.WithContext(ctx)).Order("title, uuid").Find(&dishes).Error
	return dishes, err
}

func (d *Food) UpdateDish(ctx context.Context, id uuid.UUID, in DishPatch) (*Dish, error) {
	changes := nutritionChanges(in.NutritionPer100gPatch)
	if in.Title != nil {
		changes["title"] = *in.Title
	}
	if len(changes) == 0 && in.Ingredients == nil {
		return nil, errors.New("provide at least one field to update")
	}
	var dish Dish
	err := d.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&dish, "uuid = ?", id).Error; err != nil {
			return err
		}
		if len(changes) != 0 {
			if err := tx.Model(&Dish{}).Where("uuid = ?", id).Updates(changes).Error; err != nil {
				return err
			}
		}
		if in.Ingredients != nil {
			if err := replaceDishIngredients(tx, id, in.Ingredients); err != nil {
				return err
			}
		}
		return dishQuery(tx).First(&dish, "uuid = ?", id).Error
	})
	return &dish, err
}

// DeleteDish removes its ingredients, never its products or diary snapshots.
func (d *Food) DeleteDish(ctx context.Context, id uuid.UUID) error {
	return requireRow(d.db.WithContext(ctx).Where("uuid = ?", id).Delete(&Dish{}))
}

func dishQuery(tx *gorm.DB) *gorm.DB {
	return tx.Preload("Ingredients", func(tx *gorm.DB) *gorm.DB { return tx.Order("uuid") })
}

func replaceDishIngredients(tx *gorm.DB, id uuid.UUID, in []DishIngredientSpec) error {
	if err := tx.Where("dish_uuid = ?", id).Delete(&DishIngredient{}).Error; err != nil {
		return err
	}
	if len(in) == 0 {
		return nil
	}
	rows := make([]DishIngredient, len(in))
	for i := range in {
		rows[i] = DishIngredient{DishUUID: id, ProductUUID: in[i].ProductUUID, WeightG: in[i].WeightG}
	}
	return tx.Create(&rows).Error
}

func (d *Food) CreateDishIngredient(ctx context.Context, in DishIngredientInput) (*DishIngredient, error) {
	ingredient := DishIngredient{DishUUID: in.DishUUID, ProductUUID: in.ProductUUID, WeightG: in.WeightG}
	err := d.db.WithContext(ctx).Clauses(clause.Returning{}).Create(&ingredient).Error
	return &ingredient, err
}

func (d *Food) GetDishIngredient(ctx context.Context, id uuid.UUID) (*DishIngredient, error) {
	var ingredient DishIngredient
	err := d.db.WithContext(ctx).First(&ingredient, "uuid = ?", id).Error
	return &ingredient, err
}

// ListDishIngredients returns the ingredient rows of one current dish.
func (d *Food) ListDishIngredients(ctx context.Context, dishID uuid.UUID) ([]DishIngredient, error) {
	ingredients := make([]DishIngredient, 0)
	err := d.db.WithContext(ctx).Where("dish_uuid = ?", dishID).Order("uuid").Find(&ingredients).Error
	return ingredients, err
}

func (d *Food) UpdateDishIngredient(ctx context.Context, id uuid.UUID, in DishIngredientPatch) (*DishIngredient, error) {
	changes := make(map[string]any)
	if in.DishUUID != nil {
		changes["dish_uuid"] = *in.DishUUID
	}
	if in.ProductUUID != nil {
		changes["product_uuid"] = *in.ProductUUID
	}
	if in.WeightG != nil {
		changes["weight_g"] = *in.WeightG
	}
	if len(changes) == 0 {
		return nil, errors.New("provide at least one field to update")
	}
	var ingredient DishIngredient
	err := requireRow(d.db.WithContext(ctx).Model(&ingredient).Clauses(clause.Returning{}).
		Where("uuid = ?", id).Updates(changes))
	return &ingredient, err
}

func (d *Food) DeleteDishIngredient(ctx context.Context, id uuid.UUID) error {
	return requireRow(d.db.WithContext(ctx).Where("uuid = ?", id).Delete(&DishIngredient{}))
}

// CreateFoodRecord stores a supplied snapshot without reading a product or dish.
func (d *Food) CreateFoodRecord(ctx context.Context, in FoodRecordInput) (*FoodRecord, error) {
	record := FoodRecord{Title: in.Title, NutritionPer100g: in.NutritionPer100g}
	err := d.db.WithContext(ctx).Clauses(clause.Returning{}).Create(&record).Error
	return &record, err
}

func (d *Food) GetFoodRecord(ctx context.Context, id uuid.UUID) (*FoodRecord, error) {
	var record FoodRecord
	err := d.db.WithContext(ctx).First(&record, "uuid = ?", id).Error
	return &record, err
}

func (d *Food) ListFoodRecords(ctx context.Context) ([]FoodRecord, error) {
	records := make([]FoodRecord, 0)
	err := d.db.WithContext(ctx).Order("uuid").Find(&records).Error
	return records, err
}

// UpdateFoodRecord is an explicit snapshot correction.
func (d *Food) UpdateFoodRecord(ctx context.Context, id uuid.UUID, in FoodRecordPatch) (*FoodRecord, error) {
	changes := nutritionChanges(in.NutritionPer100gPatch)
	if in.Title != nil {
		changes["title"] = *in.Title
	}
	if len(changes) == 0 {
		return nil, errors.New("provide at least one field to update")
	}
	var record FoodRecord
	err := requireRow(d.db.WithContext(ctx).Model(&record).Clauses(clause.Returning{}).
		Where("uuid = ?", id).Updates(changes))
	return &record, err
}

// DeleteFoodRecord rejects records that are still referenced by diary items.
func (d *Food) DeleteFoodRecord(ctx context.Context, id uuid.UUID) error {
	return requireRow(d.db.WithContext(ctx).Where("uuid = ?", id).Delete(&FoodRecord{}))
}

func (d *Food) CreateMeal(ctx context.Context, in MealInput) (*Meal, error) {
	meal := Meal{MealType: in.MealType, MealDate: in.MealDate, Notes: in.Notes, Items: make([]MealItem, len(in.Items))}
	err := d.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit(clause.Associations).Clauses(clause.Returning{}).Create(&meal).Error; err != nil {
			return err
		}
		for i := range in.Items {
			item, err := createMealPortion(tx, meal.UUID, in.Items[i])
			if err != nil {
				return err
			}
			meal.Items[i] = *item
		}
		return nil
	})
	return &meal, err
}

func (d *Food) GetMeal(ctx context.Context, id uuid.UUID) (*Meal, error) {
	var meal Meal
	err := mealQuery(d.db.WithContext(ctx)).First(&meal, "uuid = ?", id).Error
	return &meal, err
}

func (d *Food) ListMeals(ctx context.Context, filter MealFilter) ([]Meal, error) {
	meals := make([]Meal, 0)
	query := mealQuery(d.db.WithContext(ctx))
	if filter.DateFrom != nil {
		query = query.Where("meal_date >= ?", filter.DateFrom.Format("2006-01-02"))
	}
	if filter.DateTo != nil {
		query = query.Where("meal_date <= ?", filter.DateTo.Format("2006-01-02"))
	}
	err := query.Order("meal_date, created_at, uuid").Find(&meals).Error
	return meals, err
}

func (d *Food) UpdateMeal(ctx context.Context, id uuid.UUID, in MealPatch) (*Meal, error) {
	changes := make(map[string]any)
	if in.MealType != nil {
		changes["meal_type"] = *in.MealType
	}
	if in.MealDate != nil {
		changes["meal_date"] = *in.MealDate
	}
	if in.Notes != nil {
		changes["notes"] = *in.Notes
	}
	if len(changes) == 0 {
		return nil, errors.New("provide at least one field to update")
	}
	if err := requireRow(d.db.WithContext(ctx).Model(&Meal{}).Where("uuid = ?", id).Updates(changes)); err != nil {
		return nil, err
	}
	return d.GetMeal(ctx, id)
}

// DeleteMeal cascades its items and removes only their now-unused snapshots.
func (d *Food) DeleteMeal(ctx context.Context, id uuid.UUID) error {
	return d.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var meal Meal
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&meal, "uuid = ?", id).Error; err != nil {
			return err
		}
		var items []MealItem
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("meal_uuid = ?", id).
			Order("uuid").Find(&items).Error; err != nil {
			return err
		}
		if err := tx.Delete(&meal).Error; err != nil {
			return err
		}
		ids := make([]uuid.UUID, len(items))
		for i := range items {
			ids[i] = items[i].FoodRecordUUID
		}
		return deleteUnusedFoodRecords(tx, ids)
	})
}

func mealQuery(tx *gorm.DB) *gorm.DB {
	return tx.Preload("Items", func(tx *gorm.DB) *gorm.DB { return tx.Order("uuid") }).Preload("Items.FoodRecord")
}

func (d *Food) CreateMealItem(ctx context.Context, in MealItemInput) (*MealItem, error) {
	var item *MealItem
	err := d.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var meal Meal
		if err := tx.Select("uuid").Clauses(clause.Locking{Strength: "KEY SHARE"}).First(&meal, "uuid = ?", in.MealUUID).Error; err != nil {
			return err
		}
		var err error
		item, err = createMealPortion(tx, in.MealUUID, in.MealItemSpec)
		return err
	})
	return item, err
}

func createMealPortion(tx *gorm.DB, mealID uuid.UUID, in MealItemSpec) (*MealItem, error) {
	record, err := createFoodSnapshot(tx, in.FoodSnapshotInput)
	if err != nil {
		return nil, err
	}
	item := MealItem{MealUUID: mealID, FoodRecordUUID: record.UUID, EatenWeightG: in.EatenWeightG}
	if err := tx.Omit(clause.Associations).Clauses(clause.Returning{}).Create(&item).Error; err != nil {
		return nil, err
	}
	item.FoodRecord = record
	return &item, nil
}

func createFoodSnapshot(tx *gorm.DB, in FoodSnapshotInput) (*FoodRecord, error) {
	sources := 0
	if in.ProductUUID != nil {
		sources++
	}
	if in.DishUUID != nil {
		sources++
	}
	if in.Food != nil {
		sources++
	}
	if sources != 1 {
		return nil, errors.New("provide exactly one of product_uuid, dish_uuid, or food")
	}
	var record FoodRecord
	if in.Food != nil {
		record.Title = in.Food.Title
		record.NutritionPer100g = in.Food.NutritionPer100g
	} else {
		table, id := "products", in.ProductUUID
		if in.DishUUID != nil {
			table, id = "dishes", in.DishUUID
		}
		if err := tx.Table(table).Select("title, kcal_per_100g, protein_per_100g, fat_per_100g, carbs_per_100g").
			Where("uuid = ?", *id).Take(&record).Error; err != nil {
			return nil, err
		}
	}
	if err := tx.Clauses(clause.Returning{}).Create(&record).Error; err != nil {
		return nil, err
	}
	return &record, nil
}

func (d *Food) GetMealItem(ctx context.Context, id uuid.UUID) (*MealItem, error) {
	var item MealItem
	err := d.db.WithContext(ctx).Preload("FoodRecord").First(&item, "uuid = ?", id).Error
	return &item, err
}

// ListMealItems returns one meal's portions with their nutritional records.
func (d *Food) ListMealItems(ctx context.Context, mealID uuid.UUID) ([]MealItem, error) {
	items := make([]MealItem, 0)
	err := d.db.WithContext(ctx).Preload("FoodRecord").Where("meal_uuid = ?", mealID).Order("uuid").Find(&items).Error
	return items, err
}

func (d *Food) UpdateMealItem(ctx context.Context, id uuid.UUID, in MealItemPatch) (*MealItem, error) {
	changes := make(map[string]any)
	if in.MealUUID != nil {
		changes["meal_uuid"] = *in.MealUUID
	}
	if in.EatenWeightG != nil {
		changes["eaten_weight_g"] = *in.EatenWeightG
	}
	if len(changes) == 0 && in.Snapshot == nil {
		return nil, errors.New("provide at least one field to update")
	}
	var item MealItem
	err := d.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&item, "uuid = ?", id).Error; err != nil {
			return err
		}
		oldRecord := item.FoodRecordUUID
		if in.Snapshot != nil {
			record, err := createFoodSnapshot(tx, *in.Snapshot)
			if err != nil {
				return err
			}
			changes["food_record_uuid"] = record.UUID
		}
		if err := tx.Model(&MealItem{}).Where("uuid = ?", id).Updates(changes).Error; err != nil {
			return err
		}
		if in.Snapshot != nil {
			if err := deleteUnusedFoodRecords(tx, []uuid.UUID{oldRecord}); err != nil {
				return err
			}
		}

		return tx.Preload("FoodRecord").First(&item, "uuid = ?", id).Error
	})
	return &item, err
}

func (d *Food) DeleteMealItem(ctx context.Context, id uuid.UUID) error {
	return d.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var item MealItem
		if err := requireRow(tx.Clauses(clause.Returning{}).Where("uuid = ?", id).Delete(&item)); err != nil {
			return err
		}
		return deleteUnusedFoodRecords(tx, []uuid.UUID{item.FoodRecordUUID})
	})
}

func deleteUnusedFoodRecords(tx *gorm.DB, ids []uuid.UUID) error {
	if len(ids) == 0 {
		return nil
	}
	// Lock candidates before checking usage so concurrent FK inserts cannot race
	// the check. Never sweep unrelated records staged by a caller.
	var records []FoodRecord
	if err := tx.Select("uuid").Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("uuid IN ?", ids).Order("uuid").Find(&records).Error; err != nil {
		return err
	}
	return tx.Where(`uuid IN ? AND NOT EXISTS (
		SELECT 1 FROM meal_items WHERE meal_items.food_record_uuid = food_records.uuid
	)`, ids).Delete(&FoodRecord{}).Error
}

func nutritionChanges(in NutritionPer100gPatch) map[string]any {
	changes := make(map[string]any)
	if in.KcalPer100g != nil {
		changes["kcal_per_100g"] = *in.KcalPer100g
	}
	if in.ProteinPer100g != nil {
		changes["protein_per_100g"] = *in.ProteinPer100g
	}
	if in.FatPer100g != nil {
		changes["fat_per_100g"] = *in.FatPer100g
	}
	if in.CarbsPer100g != nil {
		changes["carbs_per_100g"] = *in.CarbsPer100g
	}
	return changes
}
