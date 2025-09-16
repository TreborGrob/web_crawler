package crawler

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

type Product struct {
	Name     string
	Article  string
	Price    string
	Brand    string
	Features map[string]string
}

func (p *Product) String() string {
	builder := strings.Builder{}

	builder.WriteString(fmt.Sprintf(
		"Название: %s\nАртикул: %s\nЦена: %s\nБренд: %s\n",
		p.Name,
		p.Article,
		p.Price,
		p.Brand,
	))

	if len(p.Features) > 0 {
		builder.WriteString("Характеристики:\n")
		for k, v := range p.Features {
			builder.WriteString(fmt.Sprintf("  - %s: %s\n", k, v))
		}
	}

	return builder.String()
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

	product := &Product{
		Features: make(map[string]string),
	}

	product.Name = strings.TrimSpace(doc.Find(".product-title").First().Text())

	article := doc.Find(".product-info-sku").First().Text()
	article = strings.TrimSpace(strings.ReplaceAll(article, "Арт–", ""))
	product.Article = article

	price := doc.Find(".product-prices span").First().Text()
	price = strings.TrimSpace(strings.ReplaceAll(price, "руб", ""))
	product.Price = price

	doc.Find(".nav.nav-product-prop li.nav-item").Each(func(i int, s *goquery.Selection) {
		spans := s.Find("span")
		if spans.Length() == 2 {
			key := strings.TrimSpace(spans.Eq(0).Text())
			val := strings.TrimSpace(spans.Eq(1).Text())
			product.Features[key] = val

			if key == "Бренд" {
				product.Brand = val
			}
		}
	})

	if product.Brand == "" {
		product.Brand = "Unknown_Brand"
	}

	if err := addProductToExcel(product, url); err != nil {
		fmt.Printf("Ошибка записи в Excel: %v\n", err)
	} else {
		fmt.Printf("Товар %s добавлен в файл %s.xlsx\n", product.Name, product.Brand)
	}

	return product, nil
}
