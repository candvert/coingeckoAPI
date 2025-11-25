package conn

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
)

type MarketData struct {
	Prices       [][]float64 `json:"prices"`
	MarketCaps   [][]float64 `json:"market_caps"`
	TotalVolumes [][]float64 `json:"total_volumes"`
}

func HistoricalData(client *http.Client) MarketData {
	endpoint := "/coins/bitcoin/market_chart"

	params := url.Values{}
	params.Add("vs_currency", "usd")
	params.Add("days", "1")

	fullUrl := BaseUrl + endpoint + "?" + params.Encode()

	body := getData(fullUrl, client)

	var result MarketData
	if err := json.Unmarshal(body, &result); err != nil {
		log.Fatal("Unmarshal error")
	}
	fmt.Println(result.Prices[0][0])
	fmt.Println(result.Prices[0][1])
	return result
}
