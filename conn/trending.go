package conn

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

func Trending(client *http.Client) {
	type CoinItem struct {
		ID            string   `json:"id"`
	}
	type Coin struct {
		Item CoinItem `json:"item"`
	}
	type CryptoData struct {
		Coins      []Coin     `json:"coins"`
	}

	endpoint := "/search/trending"

	fullUrl := BaseUrl + endpoint

	body := getData(fullUrl, client)

	var result CryptoData
	if err := json.Unmarshal(body, &result); err != nil {
		log.Fatal("Unmarshal error")
	}
	fmt.Println(result.Coins[0].Item.ID)
}
