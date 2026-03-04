package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

// ---------------------------------------------------------------------------
// CLI — обработчики команд
// ---------------------------------------------------------------------------

func printUsage() {
	fmt.Println("usage")
}

// cmdHelp печатает usage и возвращает код 0.
func cmdHelp(args []string, app *CoffeeMachine) int {
	printUsage()
	return 0
}

// cmdMenu печатает все напитки в формате "name price" и возвращает код 0.
func cmdMenu(args []string, app *CoffeeMachine) int {
	for _, d := range app.GetMenu() {
		fmt.Printf("%s %d\n", d.Name, d.Price)
	}
	return 0
}

// cmdStats печатает агрегаты продаж и возвращает код 0.
func cmdStats(args []string, app *CoffeeMachine) int {
	orders, revenue := app.GetStats()
	fmt.Printf("orders=%d revenue=%d\n", orders, revenue)
	return 0
}

// cmdBrew обрабатывает команду "brew <drink> --pay <amount>".
// Формат: ровно 4 аргумента: ["brew", "<drink>", "--pay", "<amount>"].
// Коды: 0 — успех, 1 — бизнес-ошибка, 2 — неверный формат, 3 — ошибка сохранения.
func cmdBrew(args []string, app *CoffeeMachine) int {
	// args = ["brew", "<drink>", "--pay", "<amount>"]
	if len(args) != 4 || args[2] != "--pay" {
		printUsage()
		return 2
	}

	drink := args[1]

	// парсим сумму оплаты
	pay, err := strconv.Atoi(args[3])
	if err != nil {
		fmt.Println(ErrInvalidParams)
		return 1
	}

	steps, err := app.Brew(drink, pay)
	if err != nil {
		// ошибка сохранения → код 3
		if errors.Is(err, ErrStorage) {
			fmt.Fprintln(os.Stderr, err)
			return 3
		}
		// бизнес-ошибка → код 1
		fmt.Println(err)
		return 1
	}

	// успех — печатаем шаги рецепта построчно
	for _, step := range steps {
		fmt.Println(step.Text)
	}
	return 0
}

// cmdStock обрабатывает подкоманды: get / add / set.
func cmdStock(args []string, app *CoffeeMachine) int {
	// args = ["stock", "get|add|set", ...]
	if len(args) < 2 {
		printUsage()
		return 2
	}

	switch args[1] {
	case "get":
		return cmdStockGet(args[1:], app)
	case "add":
		return cmdStockAdd(args[1:], app)
	case "set":
		return cmdStockSet(args[1:], app)
	default:
		printUsage()
		return 2
	}
}

// cmdStockGet печатает остатки всех ингредиентов в формате "name=value".
// Порядок фиксирован: beans, milk, sugar, water.
func cmdStockGet(args []string, app *CoffeeMachine) int {
	stock := app.StockGet()
	for _, name := range []IngredientName{IngredientBeans, IngredientMilk, IngredientSugar, IngredientWater} {
		fmt.Printf("%s=%d\n", name, stock[name])
	}
	return 0
}

// cmdStockAdd обрабатывает "stock add <ingredient> <qty>".
// qty должен быть >= 1, ингредиент из whitelist.
func cmdStockAdd(args []string, app *CoffeeMachine) int {
	// args = ["add", "<ingredient>", "<qty>"]
	if len(args) != 3 {
		printUsage()
		return 2
	}

	qty, err := strconv.Atoi(args[2])
	if err != nil {
		fmt.Println(ErrInvalidParams)
		return 1
	}

	if err := app.StockAdd(args[1], qty); err != nil {
		if errors.Is(err, ErrStorage) {
			fmt.Fprintln(os.Stderr, err)
			return 3
		}
		fmt.Println(err)
		return 1
	}

	fmt.Println("ok")
	return 0
}

// cmdStockSet обрабатывает "stock set <ingredient> <qty>".
// qty должен быть >= 0, ингредиент из whitelist.
func cmdStockSet(args []string, app *CoffeeMachine) int {
	// args = ["set", "<ingredient>", "<qty>"]
	if len(args) != 3 {
		printUsage()
		return 2
	}

	qty, err := strconv.Atoi(args[2])
	if err != nil {
		fmt.Println(ErrInvalidParams)
		return 1
	}

	if err := app.StockSet(args[1], qty); err != nil {
		if errors.Is(err, ErrStorage) {
			fmt.Fprintln(os.Stderr, err)
			return 3
		}
		fmt.Println(err)
		return 1
	}

	fmt.Println("ok")
	return 0
}

// run — маршрутизатор команд. Принимает os.Args и готовый app.
// Возвращает код выхода: 0, 1, 2 или 3.
func run(args []string, app *CoffeeMachine) int {
	// args[0] — имя бинарника, args[1] — команда
	if len(args) < 2 {
		printUsage()
		return 2
	}

	switch args[1] {
	case "help":
		return cmdHelp(args[1:], app)
	case "menu":
		return cmdMenu(args[1:], app)
	case "brew":
		return cmdBrew(args[1:], app)
	case "stock":
		return cmdStock(args[1:], app)
	case "stats":
		return cmdStats(args[1:], app)
	default:
		printUsage()
		return 2
	}
}

// main — точка входа. Инициализирует Storage и CoffeeMachine,
// запускает run() и завершает процесс с нужным кодом выхода.
func main() {
	storage := newStorage("coffee.state.json")

	app, err := NewCoffeeMachine(storage)
	if err != nil {
		// ошибка загрузки состояния → код 3
		fmt.Fprintln(os.Stderr, err)
		os.Exit(3)
	}

	os.Exit(run(os.Args, app))
}
