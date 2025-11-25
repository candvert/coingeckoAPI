package conn

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

type globalData struct {
	Data struct {
		// 以各种货币计价的总市值
		Total_market_cap struct {
			Btc float64
			Eth float64
			Usd float64
		}
		Market_cap_percentage struct {
			Btc float64
			Eth float64
		}
		Market_cap_change_percentage_24h_usd float64
		Updated_at                           int64
	}
}

func GlobalData(client *http.Client) {
	endpoint := "/global"

	fullUrl := BaseUrl + endpoint

	body := getData(fullUrl, client)

	var result globalData
	if err := json.Unmarshal(body, &result); err != nil {
		log.Fatal("Unmarshal error")
	}
	fmt.Println(result.Data.Total_market_cap.Usd)
	fmt.Println(result.Data.Market_cap_change_percentage_24h_usd)
	tm := time.Unix(result.Data.Updated_at, 0)
	fmt.Println(tm.Format("2006-01-02 15:04:05"))
}
