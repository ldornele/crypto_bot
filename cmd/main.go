package main

import (
    "log"
    "time"

    "crypto-bot/internal/market"
    "crypto-bot/internal/strategy"
)

func main() {
    trader := strategy.NewTrader()

    for {
        candles, err := market.LoadCandles("BTCUSDT")
        if err != nil {
            log.Println(err)
            time.Sleep(10 * time.Second)
            continue
        }

        trader.Process(candles)

        time.Sleep(30 * time.Second)
    }
}
