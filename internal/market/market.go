package market

import (
    "encoding/json"
    "fmt"
    "net/http"
    "strconv"
)

type Candle struct {
    Close  float64
    High   float64
    Low    float64
    Volume float64
}

func LoadCandles(symbol string) ([]Candle, error) {
    url := fmt.Sprintf(
        "https://api.binance.com/api/v3/klines?symbol=%s&interval=5m&limit=100",
        symbol,
    )

    resp, err := http.Get(url)
    if err != nil {
        return nil, err
    }

    defer resp.Body.Close()

    var raw [][]interface{}

    if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
        return nil, err
    }

    candles := []Candle{}

    for _, k := range raw {
        high, _ := strconv.ParseFloat(k[2].(string), 64)
        low, _ := strconv.ParseFloat(k[3].(string), 64)
        closePrice, _ := strconv.ParseFloat(k[4].(string), 64)
        volume, _ := strconv.ParseFloat(k[5].(string), 64)

        candles = append(candles, Candle{
            Close:  closePrice,
            High:   high,
            Low:    low,
            Volume: volume,
        })
    }

    return candles, nil
}
