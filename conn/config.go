package conn

import (
	"net/http"
	"log"
	"io"
)

var BaseUrl = "https://api.coingecko.com/api/v3"
var API_Key = ""

func getData(fullUrl string, client *http.Client) []byte {
	req, err := http.NewRequest("GET", fullUrl, nil)
	if err != nil {
		log.Fatal("创建请求失败:", err)
	}

	req.Header.Set("x-cg-demo-api-key", API_Key)

	resp, err := client.Do(req)
	if err != nil {
		log.Fatal("创建请求失败2:", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal("读取响应失败:", err)
	}

	return body
}
