package main

import (
	"fmt"
	"log"
	"web_crawler/internal/crawler"
)

func main() {
	crawler.Run()

	if err := crawler.CreateSummaryReport(); err != nil {
		log.Printf("Ошибка создания отчета: %v", err)
	}

	fmt.Println("Обработка завершена!")
}
