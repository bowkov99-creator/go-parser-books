package main

import (
	"flag"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/bowkov99-creator/go-parser-books/cmd"
	"github.com/bowkov99-creator/go-parser-books/config"
"github.com/bowkov99-creator/go-parser-books/worker"
	"github.com/gocolly/colly/v2"
	"go.uber.org/zap"
)

// Category хранит информацию о категории книг
type Category struct {
	Name string // Название категории (например, "Science")
	Href string // Ссылка на страницу категории
}

// Book хранит информацию о книге
type Book struct {
	Title        string // Название книги
	Price        string // Цена книги
	Availability string // Наличие книги на складе
	Rating       string // Рейтинг книги (например, "Three", "Five")
	URL          string // Ссылка на страницу книги
}

// main - точка входа в программу
func main(){
	cli := cmd.NewCLI()

	// Регистрация команды "run"
	cli.RegisterCommand("run", "Запуск парсера", func(args []string) {
		if err := cmd.RunParser(args); err != nil {
			// Обработка ошибки, если аргументы некорректные или другая проблема
			fmt.Printf("Ошибка при запуске парсера: %v\n", err)
		}
	})

	// Добавляем команду "help" для справки
	cli.RegisterCommand("help", "Вывод справки по командам", func(args []string) {
		cli.Run()
	})

	// Запуск CLI
	cli.Run()
} {
	// Загрузка конфигурации
	cfg, err := config.LoadConfig("config/config.yaml")
	if err != nil {
		log.Fatalf("Ошибка загрузки конфигурации: %v", err)
	}

	// Использование конфигурации
	fmt.Printf("Database URL: %s\n", cfg.Database.URL)
	fmt.Printf("Worker Type: %d\n", cfg.Worker.Type)
	fmt.Printf("Max Recipes: %d\n", cfg.Worker.MaxRecipes)
	fmt.Printf("Timeout: %d\n", cfg.Worker.Timeout)
	fmt.Printf("Max Retries: %d\n", cfg.Worker.MaxRetries)
	fmt.Printf("Retry Interval: %d\n", cfg.Worker.RetryInterval)
	cli := cmd.NewCLI()

	// Команда "run" для запуска парсера
	// Регистрация команды "run"
	cli.RegisterCommand("run", "Запуск парсера", func(args []string) {
		var configPath string
		fs := flag.NewFlagSet("run", flag.ExitOnError)
		fs.StringVar(&configPath, "config", "config/config.yaml", "Путь к файлу конфигурации")
		fs.Parse(args)
		fmt.Printf("Запуск парсера с конфигурацией: %s\n", configPath)
		// Здесь будет логика запуска парсера, например, загрузка конфигурации
		if err := cmd.RunParser(args); err != nil {
			// Обработка ошибки, если аргументы некорректные или другая проблема
			fmt.Printf("Ошибка при запуске парсера: %v\n", err)
		}
	})

	// Команда "help" для отображения списка команд
	// Добавляем команду "help" для справки
	cli.RegisterCommand("help", "Вывод справки по командам", func(args []string) {
		cli.PrintHelp()
		cli.Run()
	})

	// Запуск CLI
	cli.Run()

	cfg, err = config.LoadConfig("config/config.yaml")
	if err != nil {
		log.Fatalf("Ошибка загрузки конфигурации: %v", err)
	}

	// Использование конфигурации
	fmt.Printf("Database URL: %s\n", cfg.Database.URL)
	fmt.Printf("Worker Type: %d\n", cfg.Worker.Type)
	fmt.Printf("Max Recipes: %d\n", cfg.Worker.MaxRecipes)
	fmt.Printf("Timeout: %d\n", cfg.Worker.Timeout)
	fmt.Printf("Max Retries: %d\n", cfg.Worker.MaxRetries)
	fmt.Printf("Retry Interval: %d\n", cfg.Worker.RetryInterval)

	cli = cmd.NewCLI()

	// Команда "run" для запуска парсера
	cli.RegisterCommand("run", "Запуск парсера", func(args []string) {
		var configPath string
		fs := flag.NewFlagSet("run", flag.ExitOnError)
		fs.StringVar(&configPath, "config", "config/config.yaml", "Путь к файлу конфигурации")
		fs.Parse(args)
		fmt.Printf("Запуск парсера с конфигурацией: %s\n", configPath)

		// Создаем новый логгер в режиме разработки (читаемый формат)
		logger, _ := zap.NewDevelopment()
		// defer гарантирует, что Sync будет вызван в конце main,
		// чтобы корректно закрыть логгер и записать все логи
		defer logger.Sync()

		// Получаем список категорий книг
		categories := GetCategoryList(logger)

		// Перебираем все категории
		for _, cat := range categories {
			// Логируем текущую категорию
			logger.Info("Парсинг категории", zap.String("category", cat.Name))

			// Получаем список книг в категории (максимум 10)
			books, err := GetBookList(cat.Href, 10, logger)
			if err != nil {
				// Если произошла ошибка, выводим в лог и продолжаем
				logger.Error("Ошибка при получении книг", zap.Error(err))
				continue
			}

			// Выводим информацию о каждой книге
			for _, b := range books {
				fmt.Printf("Название: %s | Цена: %s | Наличие: %s | Рейтинг: %s | URL: %s\n",
					b.Title, b.Price, b.Availability, b.Rating, b.URL)
			}
		}
	})

	// Команда "help" для отображения списка команд
	cli.RegisterCommand("help", "Вывод справки по командам", func(args []string) {
		cli.PrintHelp()
	})

	cli.Run()
}

// GetCategoryList возвращает список категорий сайта
func GetCategoryList(logger *zap.Logger) []*Category {
	var categories []*Category // Слайс для хранения категорий

	// Инициализация коллектора Colly с базовыми настройками
	c := initColly()

	// Настраиваем обработку HTML элементов, содержащих категории
	// ".side_categories ul li ul li a" - CSS селектор ссылок категорий
	c.OnHTML(".side_categories ul li ul li a", func(e *colly.HTMLElement) {
		href := e.Attr("href")            // Получаем значение href
		name := strings.TrimSpace(e.Text) // Текст ссылки - название категории
		categories = append(categories, &Category{
			Name: name,                        // Сохраняем имя категории
			Href: e.Request.AbsoluteURL(href), // Преобразуем относительный URL в абсолютный
		})
	})

	// Запускаем посещение главной страницы сайта
	c.Visit("https://toscrape.com")

	// Логируем количество найденных категорий
	logger.Info("Категории получены", zap.Int("count", len(categories)))
	return categories
}

// GetBookList возвращает список книг в категории, ограниченный maxBooks
func GetBookList(url string, maxBooks int, logger *zap.Logger) ([]*Book, error) {
	var books []*Book // Слайс для хранения книг
	count := 0        // Счетчик обработанных книг

	// Создаем новый экземпляр коллектора
	c := initColly()

	// Обработчик для каждого HTML элемента с книгой
	// "article.product_pod" - CSS селектор блока книги
	c.OnHTML("article.product_pod", func(e *colly.HTMLElement) {
		if count >= maxBooks {
			// Если достигнут лимит книг, прекращаем обработку
			return
		}

		// Получаем название книги из атрибута title
		title := e.ChildAttr("h3 a", "title")

		// Получаем ссылку на книгу
		href := e.ChildAttr("h3 a", "href")

		// Получаем цену книги
		price := e.ChildText(".price_color")

		// Получаем информацию о наличии книги
		availability := strings.TrimSpace(e.ChildText(".availability"))

		// Получаем рейтинг книги из класса <p class="star-rating Three">
		ratingClass := e.ChildAttr("p.star-rating", "class")
		rating := strings.TrimPrefix(ratingClass, "star-rating ")

		// Добавляем книгу в слайс
		books = append(books, &Book{
			Title:        title,
			Price:        price,
			Availability: availability,
			Rating:       rating,
			URL:          e.Request.AbsoluteURL(href), // Преобразуем относительный URL в абсолютный
		})

		count++ // Увеличиваем счетчик
	})

	// Посещаем страницу категории
	c.Visit(url)

	// Возвращаем список книг
	return books, nil
}

// initColly инициализирует Colly с задержкой между запросами
func initColly() *colly.Collector {
	// Создаем новый Colly-коллектор с разрешением только для домена ://toscrape.com
	c := colly.NewCollector(
		colly.AllowedDomains("://toscrape.com"),
	)

	// Ограничиваем скорость запросов, чтобы не перегружать сайт
	c.Limit(&colly.LimitRule{
		DomainGlob:  "://toscrape.com", // Для всех URL сайта
		Delay:       2 * time.Second,   // Задержка 2 секунды между запросами
		RandomDelay: 1 * time.Second,   // Дополнительная случайная задержка
	})

	return c
}
