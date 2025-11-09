package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

func main() {
	// все нужные переменные объявляем в Json файл
	multiplier := GetTimeMultiplier(time.Now())
	fmt.Println(multiplier)
	Pricekm = GetWeatherMultiplier(WeatherData{}) + GetTrafficMultiplier(Trafic)
	fmt.Println(Pricekm)
	data := struct {
		Distance       float64 `json:"distance"`
		PricePerKm     float64 `json:"pricePerKm"`
		PricePerMinute float64 `json:"pricePerMinute"`
		Duration       float64 `json:"duration"`
		BalanceCart    float64 `json:"balanceCart"`
	}{
		Distance:       20.0,
		PricePerMinute: multiplier,
		PricePerKm:     Pricekm,
		Duration:       30.0,
		BalanceCart:    10000.0,
	}

	jsonBytes, err := json.Marshal(data)
	if err != nil {
		fmt.Println("Ошибка перевода файла: ", err.Error())
		return
	}

	// ссылка на которую будет HTTP запрос
	url := "http://localhost:9011/pay"

	// создаем новый запрос
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonBytes))
	if err != nil {
		fmt.Println("Ошибка создания запроса: ", err.Error())
		return
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("Ошибка отправлении запроса: ", err.Error())
		return
	}
	// Закрываем запрос
	defer resp.Body.Close()

	// выводим ответ запроса
	fmt.Println("Ответ сервера: ", resp.Status)
}
