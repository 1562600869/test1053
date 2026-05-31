package main

import (
	"errors"
	"fmt"
	"strings"
)

var validCategories = map[string]bool{
	"碱":    true,
	"油脂":   true,
	"添加物":  true,
	"香精":   true,
	"色素":   true,
}

type Material struct {
	Name     string `json:"name"`
	Category string `json:"category"`
	Unit     string `json:"unit"`
	Stock    int    `json:"stock"`
	Price    int    `json:"price"`
}

func ValidateCategory(category string) error {
	if !validCategories[category] {
		cats := []string{"碱", "油脂", "添加物", "香精", "色素"}
		return fmt.Errorf("无效的原料类别，只能是: %s", strings.Join(cats, "/"))
	}
	return nil
}

func AddMaterial(name, category, unit string, stock, price int) error {
	if err := ValidateCategory(category); err != nil {
		return err
	}

	materials, err := LoadMaterials()
	if err != nil {
		return err
	}

	for i, m := range materials {
		if m.Name == name {
			materials[i].Stock += stock
			materials[i].Category = category
			materials[i].Unit = unit
			materials[i].Price = price
			return SaveMaterials(materials)
		}
	}

	materials = append(materials, Material{
		Name:     name,
		Category: category,
		Unit:     unit,
		Stock:    stock,
		Price:    price,
	})

	return SaveMaterials(materials)
}

func UseMaterial(name, batchName string, amount int) error {
	materials, err := LoadMaterials()
	if err != nil {
		return err
	}

	var material *Material
	materialIndex := -1
	for i, m := range materials {
		if m.Name == name {
			material = &materials[i]
			materialIndex = i
			break
		}
	}

	if material == nil {
		return errors.New("原料不存在: " + name)
	}

	if material.Stock < amount {
		return fmt.Errorf("库存不足，剩余: %d%s，需要: %d%s", material.Stock, material.Unit, amount, material.Unit)
	}

	materials[materialIndex].Stock -= amount
	if err := SaveMaterials(materials); err != nil {
		return err
	}

	return AddBatchUsage(batchName, name, amount, material.Price)
}

func GetStock() ([]Material, error) {
	return LoadMaterials()
}

func GetLowStock(threshold int) ([]Material, error) {
	materials, err := LoadMaterials()
	if err != nil {
		return nil, err
	}

	var lowStock []Material
	for _, m := range materials {
		if m.Stock < threshold {
			lowStock = append(lowStock, m)
		}
	}

	return lowStock, nil
}
