package main

import (
	"time"
	"coingecko/conn"
	"log"
	"net/http"
	"net/url"
	"github.com/go-echarts/go-echarts/v2/charts"
	"github.com/go-echarts/go-echarts/v2/opts"
)

var result conn.MarketData

func main() {
	// 配置代理
	proxyUrl, err := url.Parse("http://127.0.0.1:7897")
	if err != nil {
		log.Fatal("代理地址解析错误:", err)
	}
	myTransport := &http.Transport{
		Proxy: http.ProxyURL(proxyUrl),
	}
	client := &http.Client{
		Transport: myTransport,
	}

	// conn.CoinPrice(client)
	// conn.Trending(client)
	result = conn.HistoricalData(client)

	http.HandleFunc("/", httpserver)
	http.ListenAndServe(":8081", nil)
}

func generateXAxis(r conn.MarketData) []string {
	items := make([]string, 0)
	for _, arr := range r.Prices {
		value := int64(arr[0])/1000
		tm := time.Unix(value, 0)
		s := tm.Format("2006-01-02 15:04:05")
		items = append(items, s[6:])
	}
	return items
}

func generateLineItems(r conn.MarketData) []opts.LineData {
	items := make([]opts.LineData, 0)
	for _, arr := range r.Prices {
		items = append(items, opts.LineData{Value: arr[1]})
	}
	return items
}

func httpserver(w http.ResponseWriter, _ *http.Request) {
	line := charts.NewLine()
	line.SetGlobalOptions(
		charts.WithTitleOpts(opts.Title{Title: "bitcoin line graph", Subtitle: "Subtitle"}),
		charts.WithXAxisOpts(opts.XAxis{
			AxisLabel: &opts.AxisLabel{
				Rotate: 45,
			},
		}),
		charts.WithDataZoomOpts(opts.DataZoom{
			Type: "inside",
			Start: 0,
			End: 100,
		}),
	)
	line.SetXAxis(generateXAxis(result)).
		AddSeries("bitcoin", generateLineItems(result))
	line.Render(w)
}
