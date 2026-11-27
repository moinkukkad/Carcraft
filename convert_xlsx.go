package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/xuri/excelize/v2"
)

func main() {
	f, err := excelize.OpenFile("CarCraft_QA_Database.xlsx")
	if err != nil {
		log.Fatalf("failed to open file: %v", err)
	}
	defer f.Close()

	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		log.Fatalf("no sheets found in Excel file")
	}

	sheetName := sheets[0]
	fmt.Printf("Reading sheet: %s\n", sheetName)

	rows, err := f.GetRows(sheetName)
	if err != nil {
		log.Fatalf("failed to get rows: %v", err)
	}

	fmt.Printf("Total rows found: %d\n", len(rows))
	if len(rows) > 0 {
		fmt.Printf("Row 0 length: %d, values: %v\n", len(rows[0]), rows[0])
	}
	if len(rows) > 1 {
		fmt.Printf("Row 1 length: %d, values: %v\n", len(rows[1]), rows[1])
	}

	var output strings.Builder
	output.WriteString("CarCraft FAQ Knowledge Base:\n\n")

	qaCount := 0
	for _, row := range rows {
		if len(row) < 4 {
			continue
		}

		q := strings.TrimSpace(row[2])
		a := strings.TrimSpace(row[3])

		// Skip header rows
		if q == "" || a == "" || strings.EqualFold(q, "question") || strings.EqualFold(a, "answer") || strings.EqualFold(q, "questions") || strings.EqualFold(a, "answers") {
			continue
		}

		output.WriteString(fmt.Sprintf("[Q]: %s\n[A]: %s\n\n", q, a))
		qaCount++
	}

	wd, _ := os.Getwd()
	fmt.Printf("Working directory: %s\n", wd)

	filePath := "knowledge_base.txt"
	err = os.WriteFile(filePath, []byte(output.String()), 0644)
	if err != nil {
		log.Fatalf("failed to write knowledge_base.txt: %v", err)
	}

	fmt.Printf("Successfully converted %d Q&As to %s!\n", qaCount, filePath)
}
