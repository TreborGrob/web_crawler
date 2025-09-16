package main

import (
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

type Product struct {
	Name    string
	Article string
	Price   string
}

func handlerProduct(url string) (*Product, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("ошибка запроса: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("неожиданный статус: %d", resp.StatusCode)
	}

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("ошибка парсинга: %w", err)
	}

	product := &Product{}

	product.Name = doc.Find(".product-title").First().Text()

	article := doc.Find(".product-info-sku").First().Text()
	article = strings.TrimSpace(strings.ReplaceAll(article, "Арт–", ""))
	product.Article = article

	price := doc.Find(".product-prices span").First().Text()
	price = strings.TrimSpace(strings.ReplaceAll(price, "руб", ""))
	product.Price = price

	return product, err
}

func main() {
	url := "https://www.rozetki-online.ru/product/vyklyuchatel-tryohklavishnyy-10a-250v-tsvet-alyuminiy-jasmart-g3031s"
	product, err := handlerProduct(url)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Название: %s\n", product.Name)
	fmt.Printf("Артикул: %s\n", product.Article)
	fmt.Printf("Цена: %s\n", product.Price)
}
