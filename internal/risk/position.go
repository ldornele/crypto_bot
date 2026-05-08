package risk

type Position struct {
    EntryPrice  float64
    StopLoss    float64
    HighestSeen float64
    Quantity    float64
    Open        bool
}
