package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	cmd := os.Args[1]
	switch cmd {
	case "add-material":
		handleAddMaterial(os.Args[2:])
	case "use-material":
		handleUseMaterial(os.Args[2:])
	case "stock":
		handleStock()
	case "low":
		handleLow(os.Args[2:])
	case "batch-cost":
		handleBatchCost(os.Args[2:])
	default:
		fmt.Printf("未知命令: %s\n", cmd)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("手工肥皂原料库存和批次管理工具")
	fmt.Println()
	fmt.Println("用法:")
	fmt.Println("  go run main.go add-material <名称> --category <类别> --unit <单位> --stock <库存> --price <价格>")
	fmt.Println("  go run main.go use-material <原料名> --batch <批次名> --amount <用量>")
	fmt.Println("  go run main.go stock")
	fmt.Println("  go run main.go low --threshold <阈值>")
	fmt.Println("  go run main.go batch-cost <批次名>")
	fmt.Println()
	fmt.Println("原料类别: 碱/油脂/添加物/香精/色素")
}

func parseArgs(args []string) map[string]string {
	result := make(map[string]string)
	var positionalArg string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if len(arg) >= 2 && arg[:2] == "--" {
			key := arg[2:]
			if i+1 < len(args) && (len(args[i+1]) < 2 || args[i+1][:2] != "--") {
				result[key] = args[i+1]
				i++
			} else {
				result[key] = ""
			}
		} else if positionalArg == "" {
			positionalArg = arg
			result["_positional"] = positionalArg
		}
	}
	return result
}

func handleAddMaterial(args []string) {
	params := parseArgs(args)
	name := params["_positional"]
	if name == "" {
		fmt.Println("错误: 请指定原料名称")
		os.Exit(1)
	}

	category := params["category"]
	if category == "" {
		fmt.Println("错误: 请指定 --category 参数")
		os.Exit(1)
	}

	unit := params["unit"]
	if unit == "" {
		fmt.Println("错误: 请指定 --unit 参数")
		os.Exit(1)
	}

	stockStr := params["stock"]
	if stockStr == "" {
		fmt.Println("错误: 请指定 --stock 参数")
		os.Exit(1)
	}
	stock, err := strconv.Atoi(stockStr)
	if err != nil {
		fmt.Println("错误: --stock 必须是整数")
		os.Exit(1)
	}

	priceStr := params["price"]
	if priceStr == "" {
		fmt.Println("错误: 请指定 --price 参数 (整数分/g)")
		os.Exit(1)
	}
	price, err := strconv.Atoi(priceStr)
	if err != nil {
		fmt.Println("错误: --price 必须是整数")
		os.Exit(1)
	}

	err = AddMaterial(name, category, unit, stock, price)
	if err != nil {
		fmt.Printf("添加原料失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("成功添加/更新原料: %s\n", name)
}

func handleUseMaterial(args []string) {
	params := parseArgs(args)
	materialName := params["_positional"]
	if materialName == "" {
		fmt.Println("错误: 请指定原料名称")
		os.Exit(1)
	}

	batchName := params["batch"]
	if batchName == "" {
		fmt.Println("错误: 请指定 --batch 参数")
		os.Exit(1)
	}

	amountStr := params["amount"]
	if amountStr == "" {
		fmt.Println("错误: 请指定 --amount 参数")
		os.Exit(1)
	}
	amount, err := strconv.Atoi(amountStr)
	if err != nil {
		fmt.Println("错误: --amount 必须是整数")
		os.Exit(1)
	}

	err = UseMaterial(materialName, batchName, amount)
	if err != nil {
		fmt.Printf("记录用料失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("成功记录: 批次[%s] 使用 %s %d\n", batchName, materialName, amount)
}

func handleStock() {
	materials, err := GetStock()
	if err != nil {
		fmt.Printf("获取库存失败: %v\n", err)
		os.Exit(1)
	}

	if len(materials) == 0 {
		fmt.Println("暂无原料")
		return
	}

	fmt.Println("当前原料库存:")
	fmt.Println("------------------------")
	for _, m := range materials {
		fmt.Printf("%s [%s] | 库存: %d%s | 单价: %d分/%s\n",
			m.Name, m.Category, m.Stock, m.Unit, m.Price, m.Unit)
	}
}

func handleLow(args []string) {
	params := parseArgs(args)
	thresholdStr := params["threshold"]
	if thresholdStr == "" {
		fmt.Println("错误: 请指定 --threshold 参数")
		os.Exit(1)
	}
	threshold, err := strconv.Atoi(thresholdStr)
	if err != nil {
		fmt.Println("错误: --threshold 必须是整数")
		os.Exit(1)
	}

	materials, err := GetLowStock(threshold)
	if err != nil {
		fmt.Printf("查询失败: %v\n", err)
		os.Exit(1)
	}

	if len(materials) == 0 {
		fmt.Printf("没有库存低于 %d 的原料\n", threshold)
		return
	}

	fmt.Printf("库存低于 %d 的原料:\n", threshold)
	fmt.Println("------------------------")
	for _, m := range materials {
		fmt.Printf("%s [%s] | 库存: %d%s | 单价: %d分/%s\n",
			m.Name, m.Category, m.Stock, m.Unit, m.Price, m.Unit)
	}
}

func handleBatchCost(args []string) {
	params := parseArgs(args)
	batchName := params["_positional"]
	if batchName == "" {
		fmt.Println("错误: 请指定批次名称")
		os.Exit(1)
	}

	batch, err := GetBatchCost(batchName)
	if err != nil {
		fmt.Printf("查询失败: %v\n", err)
		os.Exit(1)
	}

	PrintBatchCost(batch)
}
