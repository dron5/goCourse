package main

import "fmt"

// ---------------------------------------------------------------------------
// CoffeeMachine — application service
// ---------------------------------------------------------------------------

// CoffeeMachine — главный объект приложения.
// Координирует Menu, Stock, Stats и Storage.
// CLI работает только через методы CoffeeMachine — не обращается к внутренним полям напрямую.
type CoffeeMachine struct {
	menu    *Menu
	stock   *Stock
	stats   *Stats
	storage *Storage
}

// NewCoffeeMachine создаёт CoffeeMachine: загружает состояние из файла,
// инициализирует Stock и Stats загруженными данными, Menu — фиксированными рецептами.
func NewCoffeeMachine(storage *Storage) (*CoffeeMachine, error) {
	state, err := storage.Load()
	if err != nil {
		return nil, err
	}
	return &CoffeeMachine{
		menu:    newMenu(),
		stock:   newStock(state.Stock),
		stats:   newStats(state.Orders, state.Revenue),
		storage: storage,
	}, nil
}

// save сохраняет текущее состояние склада и статистики в файл.
// Приватный метод — вызывается после каждой мутации (StockAdd, StockSet, Brew).
// При ошибке записи возвращает ErrStorage — CLI отдаёт код выхода 3.
func (cm *CoffeeMachine) save() error {
	orders, revenue := cm.stats.Snapshot()
	err := cm.storage.Save(&StorageData{
		Stock:   cm.stock.GetAll(),
		Orders:  orders,
		Revenue: revenue,
	})
	if err != nil {
		return fmt.Errorf("%w: %s", ErrStorage, err)
	}
	return nil
}

// GetMenu возвращает все напитки в фиксированном порядке.
// Используется командой "coffee menu".
func (cm *CoffeeMachine) GetMenu() []Drink {
	return cm.menu.ListSorted()
}

// StockGet возвращает текущие остатки всех ингредиентов.
// Используется командой "coffee stock get".
func (cm *CoffeeMachine) StockGet() map[IngredientName]int {
	return cm.stock.GetAll()
}

// StockAdd прибавляет qty к остатку ингредиента и сохраняет состояние.
// Возвращает ErrInvalidParams при неверном ингредиенте или qty < 1.
// Возвращает ErrStorage при ошибке записи в файл.
func (cm *CoffeeMachine) StockAdd(ingredient string, qty int) error {
	if err := cm.stock.Add(IngredientName(ingredient), qty); err != nil {
		return err
	}
	return cm.save()
}

// StockSet устанавливает точный остаток ингредиента и сохраняет состояние.
// Возвращает ErrInvalidParams при неверном ингредиенте или qty < 0.
// Возвращает ErrStorage при ошибке записи в файл.
func (cm *CoffeeMachine) StockSet(ingredient string, qty int) error {
	if err := cm.stock.Set(IngredientName(ingredient), qty); err != nil {
		return err
	}
	return cm.save()
}

// Brew пытается приготовить напиток.
// Порядок проверок:
//  1. Напиток существует в меню → иначе ErrDrinkNotFound
//  2. Оплата >= цена напитка    → иначе ErrInsufficientPayment
//  3. Склад покрывает рецепт    → иначе ErrInsufficientStock
//
// При успехе: списывает со склада, записывает продажу, сохраняет в файл,
// возвращает шаги рецепта для печати в CLI.
func (cm *CoffeeMachine) Brew(drink string, pay int) ([]RecipeStep, error) {
	// 1. ищем рецепт
	d, ok := cm.menu.Get(drink)
	if !ok {
		return nil, ErrDrinkNotFound
	}
	// 2. проверяем оплату
	if pay < d.Price {
		return nil, ErrInsufficientPayment
	}
	// 3. проверяем и списываем ингредиенты
	if err := cm.stock.Consume(d.Recipe.Ingredients); err != nil {
		return nil, err
	}
	// фиксируем продажу
	cm.stats.RecordSale(d.Price)
	// сохраняем состояние
	if err := cm.save(); err != nil {
		return nil, err
	}
	return d.Recipe.Steps, nil
}

// GetStats возвращает текущие агрегаты продаж.
// Используется командой "coffee stats".
func (cm *CoffeeMachine) GetStats() (orders int, revenue int) {
	return cm.stats.Snapshot()
}
