package indicators

import (
    "math"

    "crypto-bot/internal/market"
)

func ATR(candles []market.Candle, period int) float64 {
    trs := []float64{}

    for i := 1; i < len(candles); i++ {
        high := candles[i].High
        low := candles[i].Low
        prevClose := candles[i-1].Close

        tr := math.Max(high-low,
            math.Max(
                math.Abs(high-prevClose),
                math.Abs(low-prevClose),
            ),
        )

        trs = append(trs, tr)
    }

    return Average(trs[len(trs)-period:])
}

func Average(values []float64) float64 {
    sum := 0.0

    for _, v := range values {
        sum += v
    }

    return sum / float64(len(values))
}
