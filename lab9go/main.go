package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"lab9/client"
)

func main() {
	apiURL := os.Getenv("API_URL")
	if apiURL == "" {
		apiURL = "http://localhost:8080"
	}

	c := client.NewClient(apiURL)
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n=== МЕНЮ ===")
		fmt.Println("1. Показать всех пользователей")
		fmt.Println("2. Найти пользователя по ID")
		fmt.Println("3. Создать пользователя")
		fmt.Println("4. Обновить пользователя")
		fmt.Println("5. Удалить пользователя")
		fmt.Println("6. Войти (сохранить токен)")
		fmt.Println("0. Выход")
		fmt.Print("Выберите действие: ")

		choice := readInput(reader)

		switch choice {
		case "1":
			users, err := c.GetAllUsers()
			if err != nil {
				fmt.Println("❌ Ошибка:", err)
				fmt.Print("Нажмите Enter, чтобы вернуться в меню...")
				reader.ReadString('\n') // <-- ДОБАВИТЬ ПАУЗУ
				continue
			}
			if len(users) == 0 {
				fmt.Println("Список пользователей пуст.")
				fmt.Print("Нажмите Enter, чтобы вернуться в меню...")
				reader.ReadString('\n') // <-- ДОБАВИТЬ ПАУЗУ
				continue
			}
			fmt.Println("--- Список пользователей ---")
			for _, u := range users {
				fmt.Printf("ID: %d | Имя: %s | Email: %s | Возраст: %d\n", u.ID, u.Name, u.Email, u.Age)
			}
			fmt.Println("----------------------------")
			fmt.Print("Нажмите Enter, чтобы вернуться в меню...")
			reader.ReadString('\n') // <-- ДОБАВИТЬ ПАУЗУ

		case "2":
			fmt.Print("Введите ID пользователя: ")
			idStr := readInput(reader)
			u, err := c.GetUserByID(idStr)
			if err != nil {
				fmt.Println("❌ Ошибка:", err)
				continue
			}
			fmt.Printf("Найден: ID: %d | Имя: %s | Email: %s | Возраст: %d\n", u.ID, u.Name, u.Email, u.Age)

		case "3":
			fmt.Print("Имя: ")
			name := readInput(reader)
			fmt.Print("Email: ")
			email := readInput(reader)
			fmt.Print("Возраст (число): ")
			ageStr := readInput(reader)
			
			age, err := strconv.Atoi(ageStr)
			if err != nil {
				fmt.Println("❌ Ошибка: возраст должен быть числом!")
				continue
			}
			fmt.Printf("[DEBUG] Отправляем на сервер: name='%s', email='%s', age=%d\n", name, email, age)

			u, err := c.CreateUser(name, email, age)
			if err != nil {
				fmt.Println("❌ Ошибка от сервера:", err)
				continue
			}
			fmt.Printf("✅ Успешно создан пользователь с ID: %d\n", u.ID)

		case "4":
			fmt.Print("ID пользователя для обновления: ")
			idStr := readInput(reader)
			fmt.Print("Новое имя: ")
			name := readInput(reader)
			fmt.Print("Новый email: ")
			email := readInput(reader)
			fmt.Print("Новый возраст (число): ")
			ageStr := readInput(reader)
			
			age, err := strconv.Atoi(ageStr)
			if err != nil {
				fmt.Println("❌ Ошибка: возраст должен быть числом!")
				continue
			}

			u, err := c.UpdateUser(idStr, name, email, age)
			if err != nil {
				fmt.Println("❌ Ошибка от сервера:", err)
				continue
			}
			fmt.Printf("✅ Пользователь ID %d обновлен!\n", u.ID)

		case "5":
			fmt.Print("ID пользователя для удаления: ")
			idStr := readInput(reader)
			err := c.DeleteUser(idStr)
			if err != nil {
				fmt.Println("❌ Ошибка:", err)
				continue
			}
			fmt.Println("✅ Пользователь успешно удален.")

		case "6":
			fmt.Print("Введите ваш токен: ")
			token := readInput(reader)
			c.SetToken(token)
			fmt.Println("✅ Токен сохранен.")

		case "0":
			fmt.Println("До свидания!")
			return

		default:
			fmt.Println("Неверный выбор.")
		}
	}
}

// readInput надежно считывает строку и удаляет невидимые символы Windows (\r\n)
func readInput(reader *bufio.Reader) string {
	str, _ := reader.ReadString('\n')
	return strings.TrimSpace(strings.TrimSuffix(strings.TrimSuffix(str, "\n"), "\r"))
}