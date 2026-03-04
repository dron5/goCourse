package main

// ---------------------------------------------------------------------------
// Stock — склад ингредиентов
// ---------------------------------------------------------------------------

// Stock хранит текущие остатки ингредиентов.
type Stock struct {
	items map[IngredientName]int
}

// newStock создаёт пустой склад с нулевыми остатками всех 4 ингредиентов.
// Все ключи инициализируются явно — чтобы GetAll() всегда возвращал все 4 строки.
func newStock(initial map[IngredientName]int) *Stock {
	items := map[IngredientName]int{
		IngredientBeans: 0,
		IngredientWater: 0,
		IngredientMilk:  0,
		IngredientSugar: 0,
	}
	// если переданы начальные данные (загружены из файла) — применяем их
	for k, v := range initial {
		if _, known := items[k]; known {
			items[k] = v
		}
	}
	return &Stock{items: items}
}

// isValidIngredient проверяет, входит ли ингредиент в допустимый whitelist.
func isValidIngredient(name IngredientName) bool {
	switch name {
	case IngredientBeans, IngredientWater, IngredientMilk, IngredientSugar:
		return true
	}
	return false
}

// GetAll возвращает копию текущих остатков всех ингредиентов.
// Используется командой "coffee stock get".
func (s *Stock) GetAll() map[IngredientName]int {
	result := make(map[IngredientName]int, len(s.items))
	for k, v := range s.items {
		result[k] = v
	}
	return result
}

// Add прибавляет qty к остатку ингредиента.
// qty должен быть >= 1, ингредиент должен быть из whitelist.
// Иначе возвращает ErrInvalidParams.
func (s *Stock) Add(name IngredientName, qty int) error {
	if !isValidIngredient(name) {
		return ErrInvalidParams
	}
	if qty < 1 {
		return ErrInvalidParams
	}
	s.items[name] += qty
	return nil
}

// Set устанавливает точный остаток ингредиента.
// qty должен быть >= 0, ингредиент должен быть из whitelist.
// Иначе возвращает ErrInvalidParams.
func (s *Stock) Set(name IngredientName, qty int) error {
	if !isValidIngredient(name) {
		return ErrInvalidParams
	}
	if qty < 0 {
		return ErrInvalidParams
	}
	s.items[name] = qty
	return nil
}

// CanConsume проверяет, хватает ли на складе всех ингредиентов из списка req.
// Не изменяет склад. Используется перед Consume().
func (s *Stock) CanConsume(req []IngredientReq) bool {
	for _, r := range req {
		if s.items[r.Name] < r.Qty {
			return false
		}
	}
	return true
}

// Consume списывает ингредиенты со склада согласно списку req.
// Перед вызовом должен быть вызван CanConsume — иначе возвращает ErrInsufficientStock.
func (s *Stock) Consume(req []IngredientReq) error {
	if !s.CanConsume(req) {
		return ErrInsufficientStock
	}
	for _, r := range req {
		s.items[r.Name] -= r.Qty
	}
	return nil
}
