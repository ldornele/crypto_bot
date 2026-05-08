package indicators

func EMA(values []float64, period int) float64 {
    multiplier := 2.0 / float64(period+1)

    ema := values[0]

    for _, value := range values[1:] {
        ema = ((value - ema) * multiplier) + ema
    }

    return ema
}
