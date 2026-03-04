package main

import (
	"encoding/json"
	"errors"
	"os"
)

// ---------------------------------------------------------------------------
// Storage — персистентность состояния
// ---------------------------------------------------------------------------

// StorageData — структура для сериализации/десериализации состояния в JSON.
// Хранит склад и статистику — всё что меняется между запусками программы.
type StorageData struct {
	Stock   map[IngredientName]int `json:"stock"`
	Orders  int                    `json:"orders"`
	Revenue int                    `json:"revenue"`
}

// Storage отвечает за чтение и запись состояния в файл coffee.state.json.
// Меню не сохраняется — оно фиксированное и инициализируется в коде.
type Storage struct {
	filePath string
}

// newStorage создаёт Storage с указанным путём к файлу.
func newStorage(filePath string) *Storage {
	return &Storage{filePath: filePath}
}

// Load читает состояние из файла.
// Если файл не существует — возвращает пустое состояние (все нули), без ошибки.
// Это нормальная ситуация при первом запуске программы.
func (s *Storage) Load() (*StorageData, error) {
	data, err := os.ReadFile(s.filePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			// файл ещё не создан — возвращаем начальное пустое состояние
			return &StorageData{
				Stock: map[IngredientName]int{
					IngredientBeans: 0,
					IngredientWater: 0,
					IngredientMilk:  0,
					IngredientSugar: 0,
				},
			}, nil
		}
		return nil, err
	}

	var state StorageData
	if err := json.Unmarshal(data, &state); err != nil {
		return nil, err
	}
	return &state, nil
}

// Save сериализует состояние в JSON и записывает в файл.
// Файл перезаписывается полностью при каждом вызове.
// При ошибке записи CoffeeMachine возвращает ErrStorage → CLI даёт код выхода 3.
func (s *Storage) Save(data *StorageData) error {
	bytes, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.filePath, bytes, 0644)
}
