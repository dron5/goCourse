package main

// ---------------------------------------------------------------------------
// Stats — статистика продаж
// ---------------------------------------------------------------------------

// Stats хранит агрегаты продаж: количество заказов и суммарную выручку.
type Stats struct {
	Orders  int
	Revenue int
}

// newStats создаёт Stats с начальными значениями.
// При первом запуске передаются нули, при последующих — данные из файла.
func newStats(orders, revenue int) *Stats {
	return &Stats{
		Orders:  orders,
		Revenue: revenue,
	}
}

// RecordSale фиксирует одну продажу: увеличивает счётчик заказов
// и прибавляет цену напитка к суммарной выручке.
// Вызывается только при успешной варке в CoffeeMachine.Brew().
func (s *Stats) RecordSale(price int) {
	s.Orders++
	s.Revenue += price
}

// Snapshot возвращает текущие агрегаты без изменения состояния.
// Используется командой "coffee stats".
func (s *Stats) Snapshot() (orders int, revenue int) {
	return s.Orders, s.Revenue
}
