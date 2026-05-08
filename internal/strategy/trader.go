package strategy

import (
    "fmt"

    "crypto-bot/internal/indicators"
    "crypto-bot/internal/market"
    "crypto-bot/internal/risk"
)

type Trader struct {
    Position risk.Position
}

func NewTrader() *Trader {
    return &Trader{}
}

func (t *Trader) Process(candles []market.Candle) {
    if len(candles) < 30 {
        return
    }

    closes := extractCloses(candles)
    volumes := extractVolumes(candles)

    ema9 := indicators.EMA(closes, 9)
    ema21 := indicators.EMA(closes, 21)

    atr := indicators.ATR(candles, 14)

    currentPrice := closes[len(closes)-1]
    avgVolume := average(volumes[len(volumes)-20:])
    currentVolume := volumes[len(volumes)-1]

    if !t.Position.Open {
        if ema9 > ema21 && currentVolume > avgVolume {
            t.openPosition(currentPrice, atr)
        }

        return
    }

    t.managePosition(currentPrice, atr)
}

func (t *Trader) openPosition(price float64, atr float64) {
    stop := price - (2 * atr)

    t.Position = risk.Position{
        EntryPrice:  price,
        StopLoss:    stop,
        HighestSeen: price,
        Quantity:    1,
        Open:        true,
    }

    fmt.Printf(
        "OPEN POSITION | Entry %.2f | Stop %.2f\n",
        price,
        stop,
    )
}

func (t *Trader) managePosition(price float64, atr float64) {
    if price > t.Position.HighestSeen {
        t.Position.HighestSeen = price
    }

    trailingStop := t.Position.HighestSeen - (2 * atr)

    if trailingStop > t.Position.StopLoss {
        t.Position.StopLoss = trailingStop
    }

    pnl := (price - t.Position.EntryPrice) * t.Position.Quantity

    fmt.Printf(
        "POSITION OPEN | Current %.2f | PnL %.2f | Stop %.2f | Highest %.2f\n",
        price,
        pnl,
        t.Position.StopLoss,
        t.Position.HighestSeen,
    )

    if price <= t.Position.StopLoss {
        t.closePosition(price)
    }
}

func (t *Trader) closePosition(price float64) {
    pnl := (price - t.Position.EntryPrice) * t.Position.Quantity

    fmt.Printf(
        "CLOSE POSITION | Exit %.2f | PnL %.2f\n",
        price,
        pnl,
    )

    t.Position = risk.Position{}
}

func extractCloses(candles []market.Candle) []float64 {
    values := []float64{}

    for _, c := range candles {
        values = append(values, c.Close)
    }

    return values
}

func extractVolumes(candles []market.Candle) []float64 {
    values := []float64{}

    for _, c := range candles {
        values = append(values, c.Volume)
    }

    return values
}

func average(values []float64) float64 {
    sum := 0.0

    for _, v := range values {
        sum += v
    }

    return sum / float64(len(values))
}
