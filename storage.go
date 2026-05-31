package main

import (
	"encoding/json"
	"os"
)

const (
	materialsFile = "materials.json"
	batchesFile   = "batches.json"
)

func LoadMaterials() ([]Material, error) {
	if _, err := os.Stat(materialsFile); os.IsNotExist(err) {
		return []Material{}, nil
	}

	data, err := os.ReadFile(materialsFile)
	if err != nil {
		return nil, err
	}

	var materials []Material
	if len(data) == 0 {
		return []Material{}, nil
	}

	err = json.Unmarshal(data, &materials)
	return materials, err
}

func SaveMaterials(materials []Material) error {
	data, err := json.MarshalIndent(materials, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(materialsFile, data, 0644)
}

func LoadBatches() ([]Batch, error) {
	if _, err := os.Stat(batchesFile); os.IsNotExist(err) {
		return []Batch{}, nil
	}

	data, err := os.ReadFile(batchesFile)
	if err != nil {
		return nil, err
	}

	var batches []Batch
	if len(data) == 0 {
		return []Batch{}, nil
	}

	err = json.Unmarshal(data, &batches)
	return batches, err
}

func SaveBatches(batches []Batch) error {
	data, err := json.MarshalIndent(batches, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(batchesFile, data, 0644)
}
