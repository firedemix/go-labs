package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// User - структура, повторяющая модель из lab8
type User struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Age   int    `json:"age"`
}

// APIError - формат ошибки, который возвращает наш сервер
type APIError struct {
	Error string `json:"error"`
}

type Client struct {
	baseURL    string
	token      string
	httpClient *http.Client
}

func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *Client) SetToken(token string) {
	c.token = token
}

// doRequest - вспомогательный метод для всех запросов
func (c *Client) doRequest(method, path string, body interface{}) (*http.Response, error) {
	var reqBody []byte
	var err error
	if body != nil {
		reqBody, err = json.Marshal(body)
		if err != nil {
			return nil, err
		}
	}

	req, err := http.NewRequest(method, c.baseURL+path, bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	
	// Если есть токен — добавляем его (пункт 4 задания)
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	return c.httpClient.Do(req)
}

// parseError - извлекает сообщение об ошибке из JSON сервера
func parseError(resp *http.Response) error {
	body, _ := io.ReadAll(resp.Body)
	// Выводим в консоль то, что реально прислал сервер
	fmt.Printf("\n[DEBUG] Сервер ответил статусом %d, тело: %s\n\n", resp.StatusCode, string(body))
	
	var apiErr APIError
	if err := json.Unmarshal(body, &apiErr); err == nil && apiErr.Error != "" {
		return fmt.Errorf("%s", apiErr.Error)
	}
	return fmt.Errorf("сервер вернул код %d", resp.StatusCode)
}

func (c *Client) GetAllUsers() ([]User, error) {
	resp, err := c.doRequest(http.MethodGet, "/users", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// Читаем весь ответ от сервера
	bodyBytes, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("сервер вернул код %d: %s", resp.StatusCode, string(bodyBytes))
	}

	// Наш сервер (из lab8) оборачивает список в объект { "data": [...] }
	var result struct {
		Data []User `json:"data"`
	}

	// Пытаемся распарсить JSON
	if err := json.Unmarshal(bodyBytes, &result); err != nil {
		// Если не получилось, выводим сырой ответ в консоль для отладки
		fmt.Printf("\n[DEBUG] Ошибка парсинга JSON. Ответ от сервера:\n%s\n\n", string(bodyBytes))
		return nil, fmt.Errorf("не удалось прочитать JSON: %w", err)
	}

	return result.Data, nil
}

func (c *Client) GetUserByID(id string) (*User, error) {
	resp, err := c.doRequest(http.MethodGet, "/users/"+id, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, parseError(resp)
	}

	var u User
	if err := json.NewDecoder(resp.Body).Decode(&u); err != nil {
		return nil, err
	}
	return &u, nil
}

func (c *Client) CreateUser(name, email string, age int) (*User, error) {
	payload := map[string]interface{}{"name": name, "email": email, "age": age}
	resp, err := c.doRequest(http.MethodPost, "/users", payload)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return nil, parseError(resp)
	}

	var u User
	if err := json.NewDecoder(resp.Body).Decode(&u); err != nil {
		return nil, err
	}
	return &u, nil
}

func (c *Client) UpdateUser(id, name, email string, age int) (*User, error) {
	payload := map[string]interface{}{"name": name, "email": email, "age": age}
	resp, err := c.doRequest(http.MethodPut, "/users/"+id, payload)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, parseError(resp)
	}

	var u User
	if err := json.NewDecoder(resp.Body).Decode(&u); err != nil {
		return nil, err
	}
	return &u, nil
}

func (c *Client) DeleteUser(id string) error {
	resp, err := c.doRequest(http.MethodDelete, "/users/"+id, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		return parseError(resp)
	}
	return nil
}