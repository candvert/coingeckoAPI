package conn

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
)

type coinPrice struct {
    USD            float64 `json:"usd"`
    USDMarketCap   float64 `json:"usd_market_cap"`
    USD24HVol      float64 `json:"usd_24h_vol"`
    USD24HChange   float64 `json:"usd_24h_change"`
    LastUpdatedAt  int64   `json:"last_updated_at"`
}

type currencyResponse map[string]coinPrice

func CoinPrice(client *http.Client) {
	endpoint := "/simple/price"

	params := url.Values{}
	params.Add("ids", "bitcoin")       // 你想查的币
	params.Add("vs_currencies", "usd") // 计价货币 (美元)
	
	fullUrl := BaseUrl + endpoint + "?" + params.Encode()

	body := getData(fullUrl, client)

	var result currencyResponse
	if err := json.Unmarshal(body, &result); err != nil {
		log.Fatal("Unmarshal error")
	}
	for currencyName, data := range result {
        fmt.Printf("货币名称: %s\n", currencyName)
        fmt.Printf("  USD 价格: %.2f\n", data.USD)
        fmt.Printf("  24小时变化: %.2f%%\n", data.USD24HChange)
        // ... 其他字段
    }
}

func MultiCoinPrice(client *http.Client) {

}
