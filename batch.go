package main

import (
	"errors"
	"fmt"
)

type BatchUsage struct {
	MaterialName string `json:"material_name"`
	Amount       int    `json:"amount"`
	PricePerUnit int    `json:"price_per_unit"`
	Subtotal     int    `json:"subtotal"`
}

type Batch struct {
	Name  string       `json:"name"`
	Usage []BatchUsage `json:"usage"`
	Total int          `json:"total"`
}

func AddBatchUsage(batchName, materialName string, amount, pricePerUnit int) error {
	batches, err := LoadBatches()
	if err != nil {
		return err
	}

	subtotal := amount * pricePerUnit

	for i, b := range batches {
		if b.Name == batchName {
			batches[i].Usage = append(batches[i].Usage, BatchUsage{
				MaterialName: materialName,
				Amount:       amount,
				PricePerUnit: pricePerUnit,
				Subtotal:     subtotal,
			})
			batches[i].Total += subtotal
			return SaveBatches(batches)
		}
	}

	batches = append(batches, Batch{
		Name: batchName,
		Usage: []BatchUsage{
			{
				MaterialName: materialName,
				Amount:       amount,
				PricePerUnit: pricePerUnit,
				Subtotal:     subtotal,
			},
		},
		Total: subtotal,
	})

	return SaveBatches(batches)
}

func GetBatchCost(batchName string) (*Batch, error) {
	batches, err := LoadBatches()
	if err != nil {
		return nil, err
	}

	for _, b := range batches {
		if b.Name == batchName {
			return &b, nil
		}
	}

	return nil, errors.New("未找到该批次的用料记录")
}

func PrintBatchCost(batch *Batch) {
	fmt.Printf("批次: %s\n", batch.Name)
	fmt.Println("------------------------")
	fmt.Println("用料明细:")
	for _, u := range batch.Usage {
		fmt.Printf("  %s: %d * %d分 = %d分\n", u.MaterialName, u.Amount, u.PricePerUnit, u.Subtotal)
	}
	fmt.Println("------------------------")
	fmt.Printf("原料总成本: %d分 (%.2f元)\n", batch.Total, float64(batch.Total)/100.0)
}
