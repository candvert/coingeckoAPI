package conn

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
)

type coinData []struct {
	Current_price int
	Market_cap    int64
}

func CoinData(client *http.Client) {
	endpoint := "/coins/markets"

	params := url.Values{}
	params.Add("vs_currency", "usd")
	params.Add("ids", "bitcoin")

	fullUrl := BaseUrl + endpoint + "?" + params.Encode()

	body := getData(fullUrl, client)

	var result coinData
	if err := json.Unmarshal(body, &result); err != nil {
		log.Fatal("Unmarshal error")
	}
	fmt.Println(result[0].Current_price)
}
