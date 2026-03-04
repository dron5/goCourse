package main

import "errors"

// ---------------------------------------------------------------------------
// Бизнес-ошибки (sentinel errors)
//
// Используются в методах CoffeeMachine и Stock.
// CLI проверяет тип ошибки через errors.Is() и выбирает код выхода:
//   - бизнес-ошибки (ErrDrink*, ErrInsufficient*, ErrInvalid*) → код 1
//   - ошибка сохранения (ErrStorage)                           → код 3
// ---------------------------------------------------------------------------

var (
	// напиток не найден в меню
	ErrDrinkNotFound = errors.New("напиток не найден")

	// оплата меньше цены напитка
	ErrInsufficientPayment = errors.New("недостаточно оплаты")

	// на складе не хватает одного или нескольких ингредиентов
	ErrInsufficientStock = errors.New("не хватает ингредиентов")

	// неверный ингредиент, отрицательное количество и т.п.
	ErrInvalidParams = errors.New("некорректные параметры")

	// обёртка для ошибок Storage (код выхода 3)
	ErrStorage = errors.New("ошибка сохранения")
)

// ---------------------------------------------------------------------------
// Базовые доменные типы
// ---------------------------------------------------------------------------

// IngredientName — строго типизированное название ингредиента.
// Допустимы только 4 значения ниже — всё остальное → ErrInvalidParams.
type IngredientName string

const (
	IngredientBeans IngredientName = "beans"
	IngredientWater IngredientName = "water"
	IngredientMilk  IngredientName = "milk"
	IngredientSugar IngredientName = "sugar"
)

// IngredientReq — требование ингредиента в рецепте (название + количество)
type IngredientReq struct {
	Name IngredientName
	Qty  int
}

// RecipeStep — один шаг приготовления напитка (готовая строка для печати)
type RecipeStep struct {
	Text string
}

// Recipe — полный рецепт: список ингредиентов и шаги приготовления
type Recipe struct {
	Ingredients []IngredientReq
	Steps       []RecipeStep
}

// Drink — напиток из меню: название, цена и рецепт
type Drink struct {
	Name   string
	Price  int
	Recipe Recipe
}
