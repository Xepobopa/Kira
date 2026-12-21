package internal

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"kira/internal/api"
	"kira/internal/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// FoodService validates food commands and delegates persistence and external I/O.
type FoodService struct {
	db  *database.Food
	off *api.OpenFoodFacts
}

func NewFoodService(db *database.Food, off *api.OpenFoodFacts) *FoodService {
	return &FoodService{db: db, off: off}
}

// ==================== External lookup ====================

func (s *FoodService) LookupProductByBarcode(ctx context.Context, in LookupProductByBarcodeInput) (api.Product, error) {
	p, err := s.off.GetByBarcode(ctx, in.Barcode)
	if err != nil {
		return api.Product{}, err
	}
	return *p, nil
}

func (s *FoodService) SearchFoodProducts(ctx context.Context, in SearchFoodProductsInput) (api.SearchResult, error) {
	if in.Page == 0 {
		in.Page = 1
	}
	if in.PageSize == 0 {
		in.PageSize = 10
	}
	return s.off.Search(ctx, in.Text, in.Page, in.PageSize)
}

// ==================== Products ====================

func (s *FoodService) GetProduct(ctx context.Context, in GetProductInput) (ProductOutput, error) {
	id, err := parseFoodUUID(in.ProductUUID, "product")
	if err != nil {
		return ProductOutput{}, err
	}
	p, err := s.db.GetProduct(ctx, id)
	if err != nil {
		return ProductOutput{}, err
	}
	return productOutput(p), nil
}

func (s *FoodService) ListProducts(ctx context.Context, _ ListProductsInput) (ListProductsOutput, error) {
	products, err := s.db.ListProducts(ctx)
	if err != nil {
		return ListProductsOutput{}, err
	}
	out := ListProductsOutput{Products: make([]ProductOutput, len(products))}
	for i := range products {
		out.Products[i] = productOutput(&products[i])
	}
	return out, nil
}

func (s *FoodService) CreateProduct(ctx context.Context, in CreateProductInput) (ProductOutput, error) {
	if err := foodNonblank(in.Title, "title"); err != nil {
		return ProductOutput{}, err
	}
	nutrition, err := requiredFoodNutrition(in.FoodNutritionInput)
	if err != nil {
		return ProductOutput{}, err
	}
	p, err := s.db.CreateProduct(ctx, database.ProductInput{Title: in.Title, Barcode: in.Barcode, Source: in.Source, NutritionPer100g: nutrition})
	if err != nil {
		return ProductOutput{}, err
	}
	return productOutput(p), nil
}

func (s *FoodService) UpdateProduct(ctx context.Context, in UpdateProductInput) (ProductOutput, error) {
	id, err := parseFoodUUID(in.ProductUUID, "product")
	if err != nil {
		return ProductOutput{}, err
	}
	if in.Title != nil {
		if err := foodNonblank(*in.Title, "title"); err != nil {
			return ProductOutput{}, err
		}
	}
	if in.Barcode != nil && in.ClearBarcode {
		return ProductOutput{}, errors.New("cannot set and clear barcode")
	}
	nutrition, err := foodNutritionPatch(in.FoodNutritionPatch)
	if err != nil {
		return ProductOutput{}, err
	}
	p, err := s.db.UpdateProduct(ctx, id, database.ProductPatch{Title: in.Title, Barcode: in.Barcode, ClearBarcode: in.ClearBarcode, Source: in.Source, NutritionPer100gPatch: nutrition})
	if err != nil {
		return ProductOutput{}, err
	}
	return productOutput(p), nil
}

func (s *FoodService) DeleteProduct(ctx context.Context, in GetProductInput) (DeleteProductOutput, error) {
	id, err := parseFoodUUID(in.ProductUUID, "product")
	if err != nil {
		return DeleteProductOutput{}, err
	}
	if err := s.db.DeleteProduct(ctx, id); err != nil {
		if errors.Is(err, gorm.ErrForeignKeyViolated) {
			return DeleteProductOutput{}, errors.New("product is used by dish ingredients; change or remove those ingredients first")
		}
		return DeleteProductOutput{}, err
	}
	return DeleteProductOutput{ProductUUID: id.String(), Deleted: true}, nil
}

// ==================== Dishes and ingredients ====================

func (s *FoodService) GetDish(ctx context.Context, in GetDishInput) (DishOutput, error) {
	id, err := parseFoodUUID(in.DishUUID, "dish")
	if err != nil {
		return DishOutput{}, err
	}
	dish, err := s.db.GetDish(ctx, id)
	if err != nil {
		return DishOutput{}, err
	}
	return dishOutput(dish), nil
}

func (s *FoodService) ListDishes(ctx context.Context, _ ListDishesInput) (ListDishesOutput, error) {
	dishes, err := s.db.ListDishes(ctx)
	if err != nil {
		return ListDishesOutput{}, err
	}
	out := ListDishesOutput{Dishes: make([]DishOutput, len(dishes))}
	for i := range dishes {
		out.Dishes[i] = dishOutput(&dishes[i])
	}
	return out, nil
}

func (s *FoodService) CreateDish(ctx context.Context, in CreateDishInput) (DishOutput, error) {
	if err := foodNonblank(in.Title, "title"); err != nil {
		return DishOutput{}, err
	}
	nutrition, err := requiredFoodNutrition(in.FoodNutritionInput)
	if err != nil {
		return DishOutput{}, err
	}
	ingredients, err := foodIngredients(in.Ingredients)
	if err != nil {
		return DishOutput{}, err
	}
	dish, err := s.db.CreateDish(ctx, database.DishInput{Title: in.Title, NutritionPer100g: nutrition, Ingredients: ingredients})
	if err != nil {
		return DishOutput{}, err
	}
	return dishOutput(dish), nil
}

func (s *FoodService) UpdateDish(ctx context.Context, in UpdateDishInput) (DishOutput, error) {
	id, err := parseFoodUUID(in.DishUUID, "dish")
	if err != nil {
		return DishOutput{}, err
	}
	if in.Title != nil {
		if err := foodNonblank(*in.Title, "title"); err != nil {
			return DishOutput{}, err
		}
	}
	nutrition, err := foodNutritionPatch(in.FoodNutritionPatch)
	if err != nil {
		return DishOutput{}, err
	}
	ingredients, err := foodIngredients(in.Ingredients)
	if err != nil {
		return DishOutput{}, err
	}
	dish, err := s.db.UpdateDish(ctx, id, database.DishPatch{Title: in.Title, NutritionPer100gPatch: nutrition, Ingredients: ingredients})
	if err != nil {
		return DishOutput{}, err
	}
	return dishOutput(dish), nil
}

func (s *FoodService) DeleteDish(ctx context.Context, in GetDishInput) (DeleteDishOutput, error) {
	id, err := parseFoodUUID(in.DishUUID, "dish")
	if err != nil {
		return DeleteDishOutput{}, err
	}
	if err := s.db.DeleteDish(ctx, id); err != nil {
		return DeleteDishOutput{}, err
	}
	return DeleteDishOutput{DishUUID: id.String(), Deleted: true}, nil
}

// ==================== Meals and eaten portions ====================

func (s *FoodService) GetMeal(ctx context.Context, in GetMealInput) (MealOutput, error) {
	id, err := parseFoodUUID(in.MealUUID, "meal")
	if err != nil {
		return MealOutput{}, err
	}
	meal, err := s.db.GetMeal(ctx, id)
	if err != nil {
		return MealOutput{}, err
	}
	return mealOutput(meal), nil
}

func (s *FoodService) ListMeals(ctx context.Context, in ListMealsInput) (ListMealsOutput, error) {
	from, err := optionalFoodDate(in.DateFrom)
	if err != nil {
		return ListMealsOutput{}, err
	}
	to, err := optionalFoodDate(in.DateTo)
	if err != nil {
		return ListMealsOutput{}, err
	}
	if from != nil && to != nil && from.After(*to) {
		return ListMealsOutput{}, errors.New("date_from must not be after date_to")
	}
	meals, err := s.db.ListMeals(ctx, database.MealFilter{DateFrom: from, DateTo: to})
	if err != nil {
		return ListMealsOutput{}, err
	}
	out := ListMealsOutput{Meals: make([]MealOutput, len(meals))}
	for i := range meals {
		out.Meals[i] = mealOutput(&meals[i])
	}
	return out, nil
}

func (s *FoodService) CreateMeal(ctx context.Context, in CreateMealInput) (MealOutput, error) {
	if err := foodNonblank(in.MealType, "meal_type"); err != nil {
		return MealOutput{}, err
	}
	date, err := foodDate(in.MealDate)
	if err != nil {
		return MealOutput{}, err
	}
	items := make([]database.MealItemSpec, len(in.Items))
	for i := range in.Items {
		if err := foodWeight(in.Items[i].EatenWeightG, "eaten_weight_g"); err != nil {
			return MealOutput{}, err
		}
		snapshot, err := foodSnapshot(in.Items[i].MealFoodArgument)
		if err != nil {
			return MealOutput{}, err
		}
		items[i] = database.MealItemSpec{FoodSnapshotInput: snapshot, EatenWeightG: in.Items[i].EatenWeightG}
	}
	meal, err := s.db.CreateMeal(ctx, database.MealInput{MealType: in.MealType, MealDate: date, Notes: in.Notes, Items: items})
	if err != nil {
		return MealOutput{}, err
	}
	return mealOutput(meal), nil
}

func (s *FoodService) UpdateMeal(ctx context.Context, in UpdateMealInput) (MealOutput, error) {
	id, err := parseFoodUUID(in.MealUUID, "meal")
	if err != nil {
		return MealOutput{}, err
	}
	if in.MealType != nil {
		if err := foodNonblank(*in.MealType, "meal_type"); err != nil {
			return MealOutput{}, err
		}
	}
	date, err := optionalFoodDate(in.MealDate)
	if err != nil {
		return MealOutput{}, err
	}
	meal, err := s.db.UpdateMeal(ctx, id, database.MealPatch{MealType: in.MealType, MealDate: date, Notes: in.Notes})
	if err != nil {
		return MealOutput{}, err
	}
	return mealOutput(meal), nil
}

func (s *FoodService) DeleteMeal(ctx context.Context, in GetMealInput) (DeleteMealOutput, error) {
	id, err := parseFoodUUID(in.MealUUID, "meal")
	if err != nil {
		return DeleteMealOutput{}, err
	}
	if err := s.db.DeleteMeal(ctx, id); err != nil {
		return DeleteMealOutput{}, err
	}
	return DeleteMealOutput{MealUUID: id.String(), Deleted: true}, nil
}

func (s *FoodService) CreateMealItem(ctx context.Context, in CreateMealItemInput) (MealItemOutput, error) {
	id, err := parseFoodUUID(in.MealUUID, "meal")
	if err != nil {
		return MealItemOutput{}, err
	}
	if err := foodWeight(in.EatenWeightG, "eaten_weight_g"); err != nil {
		return MealItemOutput{}, err
	}
	snapshot, err := foodSnapshot(in.MealFoodArgument)
	if err != nil {
		return MealItemOutput{}, err
	}
	item, err := s.db.CreateMealItem(ctx, database.MealItemInput{MealUUID: id, MealItemSpec: database.MealItemSpec{FoodSnapshotInput: snapshot, EatenWeightG: in.EatenWeightG}})
	if err != nil {
		return MealItemOutput{}, err
	}
	return mealItemOutput(item), nil
}

func (s *FoodService) UpdateMealItem(ctx context.Context, in UpdateMealItemInput) (MealItemOutput, error) {
	id, err := parseFoodUUID(in.MealItemUUID, "meal item")
	if err != nil {
		return MealItemOutput{}, err
	}
	patch := database.MealItemPatch{EatenWeightG: in.EatenWeightG}
	if in.MealUUID != nil {
		mealID, err := parseFoodUUID(*in.MealUUID, "meal")
		if err != nil {
			return MealItemOutput{}, err
		}
		patch.MealUUID = &mealID
	}
	if in.EatenWeightG != nil {
		if err := foodWeight(*in.EatenWeightG, "eaten_weight_g"); err != nil {
			return MealItemOutput{}, err
		}
	}
	if in.ProductUUID != nil || in.DishUUID != nil || in.Food != nil {
		snapshot, err := foodSnapshot(in.MealFoodArgument)
		if err != nil {
			return MealItemOutput{}, err
		}
		patch.Snapshot = &snapshot
	}
	item, err := s.db.UpdateMealItem(ctx, id, patch)
	if err != nil {
		return MealItemOutput{}, err
	}
	return mealItemOutput(item), nil
}

func (s *FoodService) DeleteMealItem(ctx context.Context, in GetMealItemInput) (DeleteMealItemOutput, error) {
	id, err := parseFoodUUID(in.MealItemUUID, "meal item")
	if err != nil {
		return DeleteMealItemOutput{}, err
	}
	if err := s.db.DeleteMealItem(ctx, id); err != nil {
		return DeleteMealItemOutput{}, err
	}
	return DeleteMealItemOutput{MealItemUUID: id.String(), Deleted: true}, nil
}

// ==================== Validation and output conversion ====================

func parseFoodUUID(value, kind string) (uuid.UUID, error) {
	id, err := uuid.Parse(value)
	if err != nil || id == uuid.Nil {
		return uuid.Nil, fmt.Errorf("%s UUID must be a nonzero UUID", kind)
	}
	return id, nil
}

func foodNonblank(value, field string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%s must not be blank", field)
	}
	return nil
}

func foodWeight(value float64, field string) error {
	if math.IsNaN(value) || math.IsInf(value, 0) || value <= 0 {
		return fmt.Errorf("%s must be a positive finite number", field)
	}
	return nil
}

func foodNutritionPatch(in FoodNutritionPatch) (database.NutritionPer100gPatch, error) {
	for _, field := range [...]struct {
		name  string
		value *float64
	}{
		{"kcal_per_100g", in.KcalPer100g}, {"protein_per_100g", in.ProteinPer100g},
		{"fat_per_100g", in.FatPer100g}, {"carbs_per_100g", in.CarbsPer100g},
	} {
		if field.value != nil && (math.IsNaN(*field.value) || math.IsInf(*field.value, 0) || *field.value < 0) {
			return database.NutritionPer100gPatch{}, fmt.Errorf("%s must be a nonnegative finite number", field.name)
		}
	}
	return database.NutritionPer100gPatch{KcalPer100g: in.KcalPer100g, ProteinPer100g: in.ProteinPer100g, FatPer100g: in.FatPer100g, CarbsPer100g: in.CarbsPer100g}, nil
}

func requiredFoodNutrition(in FoodNutritionInput) (database.NutritionPer100g, error) {
	if in.KcalPer100g == nil || in.ProteinPer100g == nil || in.FatPer100g == nil || in.CarbsPer100g == nil {
		return database.NutritionPer100g{}, errors.New("all four per-100g nutrition values are required; unknown values are not zero")
	}
	if _, err := foodNutritionPatch(FoodNutritionPatch{KcalPer100g: in.KcalPer100g, ProteinPer100g: in.ProteinPer100g, FatPer100g: in.FatPer100g, CarbsPer100g: in.CarbsPer100g}); err != nil {
		return database.NutritionPer100g{}, err
	}
	return database.NutritionPer100g{KcalPer100g: *in.KcalPer100g, ProteinPer100g: *in.ProteinPer100g, FatPer100g: *in.FatPer100g, CarbsPer100g: *in.CarbsPer100g}, nil
}

func foodIngredients(in []DishIngredientArgument) ([]database.DishIngredientSpec, error) {
	if in == nil {
		return nil, nil
	}
	out := make([]database.DishIngredientSpec, len(in))
	for i := range in {
		id, err := parseFoodUUID(in[i].ProductUUID, "ingredient product")
		if err != nil {
			return nil, err
		}
		if err := foodWeight(in[i].WeightG, "weight_g"); err != nil {
			return nil, err
		}
		out[i] = database.DishIngredientSpec{ProductUUID: id, WeightG: in[i].WeightG}
	}
	return out, nil
}

func foodSnapshot(in MealFoodArgument) (database.FoodSnapshotInput, error) {
	count := 0
	if in.ProductUUID != nil {
		count++
	}
	if in.DishUUID != nil {
		count++
	}
	if in.Food != nil {
		count++
	}
	if count != 1 {
		return database.FoodSnapshotInput{}, errors.New("provide exactly one of product_uuid, dish_uuid, or food")
	}
	var out database.FoodSnapshotInput
	if in.ProductUUID != nil {
		id, err := parseFoodUUID(*in.ProductUUID, "product")
		if err != nil {
			return out, err
		}
		out.ProductUUID = &id
	}
	if in.DishUUID != nil {
		id, err := parseFoodUUID(*in.DishUUID, "dish")
		if err != nil {
			return out, err
		}
		out.DishUUID = &id
	}
	if in.Food != nil {
		if err := foodNonblank(in.Food.Title, "food title"); err != nil {
			return out, err
		}
		nutrition, err := requiredFoodNutrition(in.Food.FoodNutritionInput)
		if err != nil {
			return out, err
		}
		out.Food = &database.FoodRecordInput{Title: in.Food.Title, NutritionPer100g: nutrition}
	}
	return out, nil
}

func foodDate(value string) (time.Time, error) {
	date, err := time.Parse("2006-01-02", value)
	if err != nil {
		return time.Time{}, errors.New("date must be a valid calendar date in YYYY-MM-DD format")
	}
	return date, nil
}

func optionalFoodDate(value *string) (*time.Time, error) {
	if value == nil {
		return nil, nil
	}
	date, err := foodDate(*value)
	if err != nil {
		return nil, err
	}
	return &date, nil
}

func foodNutritionOutput(n database.NutritionPer100g) FoodNutritionOutput {
	return FoodNutritionOutput{KcalPer100g: n.KcalPer100g, ProteinPer100g: n.ProteinPer100g, FatPer100g: n.FatPer100g, CarbsPer100g: n.CarbsPer100g}
}

func productOutput(p *database.Product) ProductOutput {
	return ProductOutput{UUID: p.UUID.String(), Title: p.Title, Barcode: p.Barcode, Source: p.Source, FoodNutritionOutput: foodNutritionOutput(p.NutritionPer100g)}
}

func dishOutput(d *database.Dish) DishOutput {
	out := DishOutput{UUID: d.UUID.String(), Title: d.Title, FoodNutritionOutput: foodNutritionOutput(d.NutritionPer100g), Ingredients: make([]DishIngredientOutput, len(d.Ingredients))}
	for i := range d.Ingredients {
		row := &d.Ingredients[i]
		out.Ingredients[i] = DishIngredientOutput{UUID: row.UUID.String(), DishUUID: row.DishUUID.String(), ProductUUID: row.ProductUUID.String(), WeightG: row.WeightG}
	}
	return out
}

func mealItemOutput(i *database.MealItem) MealItemOutput {
	r := i.FoodRecord
	return MealItemOutput{
		UUID:           i.UUID.String(),
		MealUUID:       i.MealUUID.String(),
		FoodRecordUUID: i.FoodRecordUUID.String(),
		EatenWeightG:   i.EatenWeightG,
		Nutrition: FoodNutritionTotalsOutput{
			Kcal:     i.EatenWeightG / 100.0 * i.FoodRecord.KcalPer100g,
			ProteinG: i.EatenWeightG / 100.0 * i.FoodRecord.ProteinPer100g,
			CarbsG:   i.EatenWeightG / 100.0 * i.FoodRecord.CarbsPer100g,
			FatG:     i.EatenWeightG / 100.0 * i.FoodRecord.FatPer100g,
		},
		FoodRecord: FoodRecordOutput{UUID: r.UUID.String(), Title: r.Title, FoodNutritionOutput: foodNutritionOutput(r.NutritionPer100g)}}
}

func mealOutput(m *database.Meal) MealOutput {
	out := MealOutput{UUID: m.UUID.String(), MealType: m.MealType, MealDate: m.MealDate.Format("2006-01-02"), Notes: m.Notes, CreatedAt: m.CreatedAt.Format(time.RFC3339Nano), Items: make([]MealItemOutput, len(m.Items))}
	for i := range m.Items {
		out.Items[i] = mealItemOutput(&m.Items[i])
	}
	return out
}
