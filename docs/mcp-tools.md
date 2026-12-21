# MCP tools

The backend exposes 31 tools through `/mcp`. This is a single-user backend; tools do not take a user ID.

Registrations: [internal/mcp.go](../internal/mcp.go). Input/output fields: [internal/types.go](../internal/types.go). Storage: [database reference](database.md).

## General

| Tool | Description |
| --- | --- |
| `ping` | Check the MCP connection; returns `pong`. |

## Tasks

| Tool | Description |
| --- | --- |
| `get_task` | Get a task by `task_uuid`, including its status, completion timestamp, and complete nested subtree. |
| `list_tasks` | Return root tasks with recursively nested children, including completed tasks awaiting cleanup. Use this to discover task UUIDs. |
| `create_task` | Create a task, optionally under `parent_uuid`. Importance is `high`, `normal`, or `low` (default `normal`); status is `todo`, `in_progress`, or `done` (default `todo`). An unfinished task cannot be created under a completed ancestor. |
| `update_task` | Patch a task, preserving omitted fields. Move its subtree with `parent_uuid`; detach with `clear_parent`; remove a deadline with `clear_deadline`. Reject hierarchy cycles and completing a task with unfinished descendants. Reopening clears `done_at`; unfinished tasks cannot remain under completed ancestors. |
| `delete_task` | Permanently delete one task. Tasks with children must have those children explicitly moved or deleted first; deletion never cascades. |

Task deadlines require RFC3339 timestamps with an explicit timezone; date-only deadlines are not supported. Do not invent a clock time. Completion sets `done_at`; patching an already-completed task preserves it. Background cleanup runs at startup and hourly, deleting eligible completed tasks older than 24 hours, leaf-first.

## Notes

| Tool | Description |
| --- | --- |
| `get_note` | Get a note by `note_uuid`, including outgoing links. Linked notes are not recursively expanded. |
| `list_notes` | List all notes, their classification fields, and outgoing links. Filtering by topic or intent is performed by the caller. |
| `create_note` | Save nonblank original text or a URL in `full_content`. Optionally supply `short_description`, `topic`, `subtopic`, `intent`, and links to existing notes. |
| `update_note` | Patch a note. Omitted text fields are preserved; empty strings clear optional text. Omitted `links` preserves outgoing links; a supplied list replaces all of them; `[]` clears them. |
| `delete_note` | Permanently delete a note and its incoming/outgoing links, without deleting connected notes. |

Links use `{target_note_uuid, kind}`. `kind` is `related` or `subnote`; a subnote edge points from the containing note to its child. Self-links and subnote cycles are rejected. Related links are directional and may cycle.

## Food lookup

| Tool | Description |
| --- | --- |
| `lookup_product_by_barcode` | Look up a string `barcode` in Open Food Facts without saving the result. Unknown nutrients remain `null`, not zero. |
| `search_food_products` | Search Open Food Facts using `text`. Optional `page` and `page_size` default to 1 and 10. Results are not saved automatically; unknown nutrients remain `null`, and `timed_out` indicates partial upstream results. |

Open Food Facts reads require `OPEN_FOOD_FACTS_USER_AGENT` in the backend environment, but no API key.

## Products

| Tool | Description |
| --- | --- |
| `get_product` | Get a saved product by `product_uuid`. |
| `list_products` | List saved current products with UUIDs, optional barcodes, sources, and nutrition per 100 g. |
| `create_product` | Save a product with its title and all four per-100 g nutrition values. Barcode and source are optional. |
| `update_product` | Patch a product. Omitted fields are preserved; `clear_barcode` removes its barcode and cannot accompany `barcode`; an empty `source` clears it. Does not change saved dish nutrition or historical food snapshots. |
| `delete_product` | Permanently delete a product, unless a dish ingredient still references it. Historical food snapshots remain intact. |

## Dishes and ingredients

| Tool | Description |
| --- | --- |
| `get_dish` | Get a current dish by `dish_uuid`, including ingredient product UUIDs and gram weights. |
| `list_dishes` | List current dishes with ingredients and supplied nutrition per 100 g. |
| `create_dish` | Atomically save a dish with its title, all four per-100 g nutrition values, and optional `ingredients` entries containing `product_uuid` and positive `weight_g`. |
| `update_dish` | Atomically patch a dish. Omitted `ingredients` preserves the list; a supplied list replaces every ingredient; `[]` clears it. Read the current dish before changing one ingredient so the others are preserved. Historical snapshots stay unchanged. |
| `delete_dish` | Permanently delete a dish and its ingredient links, without deleting products or historical snapshots. |

Ingredient changes are made through dish tools; there are no separate ingredient MCP tools. Dish nutrition is supplied explicitly rather than derived from ingredient weights.

## Meals

| Tool | Description |
| --- | --- |
| `get_meal` | Get a meal by `meal_uuid`, including its portions, eaten weights, independent food snapshots, and consumed nutrition for each portion. |
| `list_meals` | List meals and their full portions, optionally filtered by inclusive `date_from` / `date_to` calendar dates. Set both bounds to the same date for one day; omit both to list all meals. |
| `create_meal` | Atomically create a meal with `meal_type`, `meal_date`, optional `notes`, and optional initial `items`. Each item creates a fresh independent food snapshot; failure rolls back the complete operation. |
| `update_meal` | Patch `meal_type`, `meal_date`, or `notes`. Omitted fields are preserved; empty notes clear them. Portions are not replaced; use meal-item tools to edit them. |
| `delete_meal` | Permanently delete a meal and its portions. Remove only their now-unused snapshots, preserving shared/unrelated records and current products/dishes. |

`meal_date` is an explicit `YYYY-MM-DD` calendar date, not the creation timestamp. `meal_type` is nonblank free text, such as `breakfast` or `dinner`.

## Meal portions

| Tool | Description |
| --- | --- |
| `create_meal_item` | Add a portion to an existing `meal_uuid`, supplying positive `eaten_weight_g` and exactly one food source. Creates a fresh independent snapshot and returns consumed nutrition. |
| `update_meal_item` | Patch a portion by `meal_item_uuid`: change eaten weight, move it to another `meal_uuid`, or replace its food source. Weight-only edits preserve the snapshot; food corrections create a replacement snapshot for this portion only. Returned nutrition reflects the updated portion. |
| `delete_meal_item` | Permanently delete a portion and its snapshot if no other portion uses it. The meal and current products/dishes remain. |

Each initial meal item or new portion takes exactly one source:

- `product_uuid`: copy a saved product's title and nutrition.
- `dish_uuid`: copy a saved dish's title and nutrition.
- `food`: provide an inline title and all four per-100 g nutrition values.

A portion's snapshot has no live product/dish foreign key. Editing or deleting the source cannot change meal history. There are no separate food-record MCP tools; correct recorded food through `update_meal_item`.

## Nutrition conventions

- Inputs use `kcal_per_100g`, `protein_per_100g`, `fat_per_100g`, and `carbs_per_100g`. Macros are in grams. All four values are required when creating a food or inline snapshot; measured zero is valid, unknown is not zero.
- Each returned portion has `nutrition` containing consumed `kcal`, `protein_g`, `fat_g`, and `carbs_g`: snapshot value × `eaten_weight_g` / 100. Do not multiply these totals by weight again.
- The nested `food_record` retains its original per-100 g nutrition. Meal reads and creates/updates use the same portion output; portion creates/updates also return calculated nutrition.
- Meal/day aggregate fields are not returned. Sum portion `nutrition` for a recap; no additional calculation tool or stored totals are needed.
