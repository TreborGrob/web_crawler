package crawler

import (
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync"

	"github.com/xuri/excelize/v2"

	"golang.org/x/net/html"
)

var excelFiles sync.Map
var excelMutex sync.Mutex

func getExcelFileForBrand(brand string) (*excelize.File, error) {

	cleanBrand := strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == ' ' {
			return r
		}
		return -1
	}, brand)

	if cleanBrand == "" {
		cleanBrand = "Unknown_Brand"
	}

	filename := fmt.Sprintf("%s.xlsx", cleanBrand)

	if file, ok := excelFiles.Load(filename); ok {
		return file.(*excelize.File), nil
	}

	excelMutex.Lock()
	defer excelMutex.Unlock()

	f := excelize.NewFile()

	headers := []string{"Название", "Артикул", "Цена", "Бренд", "URL", "Характеристики"}
	for i, header := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue("Sheet1", cell, header)
	}

	if err := f.SaveAs(filename); err != nil {
		return nil, err
	}

	excelFiles.Store(filename, f)
	return f, nil
}

func addProductToExcel(product *Product, url string) error {
	file, err := getExcelFileForBrand(product.Brand)
	if err != nil {
		return err
	}

	rows, err := file.GetRows("Sheet1")
	if err != nil {
		return err
	}

	rowNum := len(rows) + 1

	file.SetCellValue("Sheet1", fmt.Sprintf("A%d", rowNum), product.Name)
	file.SetCellValue("Sheet1", fmt.Sprintf("B%d", rowNum), product.Article)
	file.SetCellValue("Sheet1", fmt.Sprintf("C%d", rowNum), product.Price)
	file.SetCellValue("Sheet1", fmt.Sprintf("D%d", rowNum), product.Brand)
	file.SetCellValue("Sheet1", fmt.Sprintf("E%d", rowNum), url)

	features := ""
	for k, v := range product.Features {
		features += fmt.Sprintf("%s: %s; ", k, v)
	}
	file.SetCellValue("Sheet1", fmt.Sprintf("F%d", rowNum), strings.TrimSuffix(features, "; "))

	return file.Save()
}

func closeAllExcelFiles() {
	excelFiles.Range(func(key, value interface{}) bool {
		if file, ok := value.(*excelize.File); ok {
			file.Save()
			file.Close()
		}
		return true
	})
}
func fixURL(link string) string {
	if strings.HasPrefix(link, "http://") || strings.HasPrefix(link, "https://") {
		return link
	}

	if strings.HasPrefix(link, "/") {
		return "https://www.rozetki-online.ru" + link
	}

	return "https://www.rozetki-online.ru/" + link
}

func parseLinks(url string, linksChan chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()

	resp, err := http.Get(url)
	if err != nil {
		fmt.Println("Ошибка запроса:", err)
		return
	}
	defer resp.Body.Close()

	doc, err := html.Parse(resp.Body)
	if err != nil {
		fmt.Println("Ошибка парсинга:", err)
		return
	}

	var f func(*html.Node)
	f = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "a" {
			for _, attr := range n.Attr {
				if attr.Key == "href" {
					link := fixURL(attr.Val)
					if strings.Contains(link, "product") || strings.Contains(link, "collection") {
						linksChan <- link
					}
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			f(c)
		}
	}
	f(doc)
}

func Run() {
	baseURL := "https://www.rozetki-online.ru"
	linksChan := make(chan string, 100)
	var seenLinks sync.Map
	var wg sync.WaitGroup

	os.Mkdir("results", 0755)

	numWorkers := 5
	for i := 0; i < numWorkers; i++ {
		go func(id int) {
			for link := range linksChan {
				if _, loaded := seenLinks.LoadOrStore(link, true); loaded {
					continue
				}

				if strings.Contains(link, "product") {
					handlerProduct(link)
					fmt.Printf("Worker %d обработал товар %s\n", id, link)
				} else if strings.Contains(link, "collection") {
					wg.Add(1)
					go parseLinks(link, linksChan, &wg)
				}
			}
		}(i)
	}

	wg.Add(1)
	go parseLinks(baseURL, linksChan, &wg)

	wg.Wait()
	close(linksChan)

	closeAllExcelFiles()

	fmt.Println("Все задачи завершены. Файлы сохранены в текущей директории.")
}

func CreateSummaryReport() error {
	f := excelize.NewFile()
	defer f.Close()

	headers := []string{"Бренд", "Количество товаров", "Файл"}
	for i, header := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue("Sheet1", cell, header)
	}

	row := 2
	excelFiles.Range(func(key, value interface{}) bool {
		filename := key.(string)
		brand := strings.TrimSuffix(filename, ".xlsx")

		file, err := excelize.OpenFile(filename)
		if err == nil {
			defer file.Close()
			rows, _ := file.GetRows("Sheet1")
			productCount := len(rows) - 1

			f.SetCellValue("Sheet1", fmt.Sprintf("A%d", row), brand)
			f.SetCellValue("Sheet1", fmt.Sprintf("B%d", row), productCount)
			f.SetCellValue("Sheet1", fmt.Sprintf("C%d", row), filename)

			row++
		}
		return true
	})

	return f.SaveAs("summary_report.xlsx")
}
