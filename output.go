package main

import (
	"encoding/json"
	"os"
)

func SaveToJSON(products []Product, filename string) error {
	data, err := json.MarshalIndent(products, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

func SaveToCSV(products []Product, filename string) error {
	// Простая реализация, можно расширить
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	// Заголовок
	file.WriteString("name,price,link,category\n")

	for _, p := range products {
		// Экранируем запятые в названиях
		name := `"` + p.Name + `"`
		file.WriteString(name + "," + p.Price + "," + p.Link + "," + p.Category + "\n")
	}
	return nil
}
