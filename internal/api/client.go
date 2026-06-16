package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
	"viewer/internal/models"
)

type Client struct { //to accsess them easily
	baseURL    string
	httpClient *http.Client
}

func NewClient(baseURL string) *Client { //returns a pointer bec we need to accsess the same struct everywhere
	return &Client{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second, //to prevent waiting forever if api is down
		},
	}
}

// we create a private fetch method to share across all public methods
func (c Client) fetch(endpoint string, target any) error { //interface handles different types together
	url := fmt.Sprintf("%s%s", c.baseURL, endpoint)

	resp, err := c.httpClient.Get(url) //making request
	if err != nil {
		return fmt.Errorf("request to %s failed: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK { //checking if the status is correct
		return fmt.Errorf("unexpected status code: %d from :%s", resp.StatusCode, url)
	}

	//decoding Json format
	if err := json.NewDecoder(resp.Body).Decode(target); err != nil {
		return fmt.Errorf("unexpected decoding error: %w", err)
	}
	return err
}

func (c Client) GetCars() ([]models.CarModel, error) {
	var cars []models.CarModel
	err := c.fetch("/api/models", &cars)
	if err != nil {
		return nil, err
	}
	return cars, nil
}

func (c Client) GetManufacturers() ([]models.Manufacturer, error) {
	var manufacturers []models.Manufacturer
	err := c.fetch("/api/manufacturers", &manufacturers)
	if err != nil {
		return nil, err
	}
	return manufacturers, nil
}

func (c Client) GetCategories() ([]models.Category, error) {
	var categories []models.Category
	err := c.fetch("/api/categories", &categories)
	if err != nil {
		return nil, err
	}
	return categories, nil
}
