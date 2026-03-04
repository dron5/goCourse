package main

// ---------------------------------------------------------------------------
// Menu
// ---------------------------------------------------------------------------

// Menu — меню напитков. Хранит список доступных напитков.
// Создаётся один раз через newMenu() и никогда не изменяется.
type Menu struct {
	drinks map[string]Drink
}

// Get ищет напиток по названию.
// Возвращает (Drink, true) если найден, (Drink{}, false) если нет.
func (m *Menu) Get(name string) (Drink, bool) {
	d, ok := m.drinks[name]
	return d, ok
}

// ListSorted возвращает все напитки в фиксированном порядке.
// Порядок жёстко задан — для стабильного вывода команды "coffee menu".
func (m *Menu) ListSorted() []Drink {
	// порядок фиксирован по спецификации: espresso, americano, latte
	names := []string{"espresso", "americano", "latte"}
	result := make([]Drink, 0, len(names))
	for _, name := range names {
		if d, ok := m.drinks[name]; ok {
			result = append(result, d)
		}
	}
	return result
}

// newMenu создаёт меню с тремя фиксированными рецептами.
// Рецепты зашиты в код согласно спецификации — не читаются из файла.
func newMenu() *Menu {
	drinks := map[string]Drink{
		"espresso": {
			Name:  "espresso",
			Price: 150,
			Recipe: Recipe{
				Ingredients: []IngredientReq{
					{Name: IngredientBeans, Qty: 8},
					{Name: IngredientWater, Qty: 30},
				},
				Steps: []RecipeStep{
					{Text: "grind"},
					{Text: "tamp"},
					{Text: "brew 25s"},
				},
			},
		},
		"americano": {
			Name:  "americano",
			Price: 180,
			Recipe: Recipe{
				Ingredients: []IngredientReq{
					{Name: IngredientBeans, Qty: 8},
					{Name: IngredientWater, Qty: 120},
				},
				Steps: []RecipeStep{
					{Text: "grind"},
					{Text: "brew 25s"},
					{Text: "add water"},
				},
			},
		},
		"latte": {
			Name:  "latte",
			Price: 220,
			Recipe: Recipe{
				Ingredients: []IngredientReq{
					{Name: IngredientBeans, Qty: 8},
					{Name: IngredientWater, Qty: 30},
					{Name: IngredientMilk, Qty: 150},
				},
				Steps: []RecipeStep{
					{Text: "grind"},
					{Text: "brew 25s"},
					{Text: "steam milk"},
					{Text: "mix"},
				},
			},
		},
	}
	return &Menu{drinks: drinks}
}
