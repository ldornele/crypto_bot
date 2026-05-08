# Crypto Trading Bot v2

Paper trading bot for volatile cryptocurrencies.

## Features

* EMA crossover strategy
* ATR stop-loss
* Trailing stop
* Real-time PnL logs
* Binance public market API integration
* Conservative trend-following approach

---

# Running the Bot

```bash
go run ./cmd
```

---

# Understanding the Bot Output

Example execution:

```text
OPEN POSITION | Entry 80190.95 | Stop 79948.04
POSITION OPEN | Current 80175.46 | PnL -15.49 | Stop 79948.04 | Highest 80190.95
POSITION OPEN | Current 80170.84 | PnL -20.11 | Stop 79948.04 | Highest 80190.95
POSITION OPEN | Current 80185.93 | PnL -5.02 | Stop 79948.04 | Highest 80190.95
POSITION OPEN | Current 80216.08 | PnL 25.13 | Stop 79971.79 | Highest 80216.08
POSITION OPEN | Current 80241.20 | PnL 50.25 | Stop 80005.50 | Highest 80241.20
POSITION OPEN | Current 80221.10 | PnL 30.15 | Stop 80005.50 | Highest 80241.20
POSITION OPEN | Current 80191.58 | PnL 0.63 | Stop 80005.50 | Highest 80241.20
POSITION OPEN | Current 80175.78 | PnL -15.17 | Stop 80005.50 | Highest 80241.20
POSITION OPEN | Current 80176.22 | PnL -14.73 | Stop 80005.50 | Highest 80241.20
POSITION OPEN | Current 80180.89 | PnL -10.06 | Stop 80005.50 | Highest 80241.20
POSITION OPEN | Current 80199.62 | PnL 8.67 | Stop 80005.50 | Highest 80241.20
POSITION OPEN | Current 80176.25 | PnL -14.70 | Stop 80005.50 | Highest 80241.20
POSITION OPEN | Current 80194.76 | PnL 3.81 | Stop 80005.50 | Highest 80241.20
POSITION OPEN | Current 80183.60 | PnL -7.35 | Stop 80005.50 | Highest 80241.20
```

---

# Output Explanation

## OPEN POSITION

```text
OPEN POSITION | Entry 80190.95 | Stop 79948.04
```

The bot identified a bullish trend and opened a simulated BUY position.

* Entry: buy price
* Stop: initial stop-loss price

If the market drops below the stop-loss level, the bot automatically closes the trade.

---

## POSITION OPEN

```text
POSITION OPEN | Current 80175.46 | PnL -15.49 | Stop 79948.04 | Highest 80190.95
```

The position is still active.

Fields:

| Field   | Description                                    |
| ------- | ---------------------------------------------- |
| Current | Current market price                           |
| PnL     | Current profit or loss                         |
| Stop    | Current trailing stop-loss                     |
| Highest | Highest price reached since entering the trade |

---

# What Happened in This Example

## Initial Movement

After opening the trade at:

```text
80190.95
```

The market initially moved slightly down:

```text
PnL -15.49
PnL -20.11
```

This means the trade was temporarily losing money.

---

## Market Recovery

Later, the price increased:

```text
POSITION OPEN | Current 80216.08 | PnL 25.13
POSITION OPEN | Current 80241.20 | PnL 50.25
```

Now the trade became profitable.

---

# Trailing Stop Behavior

As the market moved higher:

```text
Highest 80241.20
```

The bot automatically increased the stop-loss:

```text
Stop 80005.50
```

This is called a trailing stop.

The trailing stop helps:

* protect profits
* reduce downside risk
* lock in gains while allowing the trend to continue

---

# Important Observation

Even after the market retraced:

```text
POSITION OPEN | Current 80175.78 | PnL -15.17
```

The stop-loss remained higher:

```text
Stop 80005.50
```

This means the bot preserved part of the gains already achieved.

---

# Current State

At the end of the logs:

```text
POSITION OPEN | Current 80183.60 | PnL -7.35 | Stop 80005.50
```

The trade is still open.

The bot is waiting for one of two conditions:

1. The market continues higher
2. The market falls below the trailing stop

If the stop-loss is triggered, the bot closes the position automatically.

---

# Important Notes

This project currently performs:

* paper trading only
* no real orders
* no real money involved

It is designed for:

* strategy validation
* experimentation
* learning algorithmic trading
* future production evolution

---

# Future Improvements

Potential upgrades:

* Binance Testnet integration
* Real order execution
* Portfolio management
* Multi-asset trading
* PostgreSQL trade history
* Prometheus metrics
* Grafana dashboards
* Telegram/Slack notifications
* Websocket live market data
* Backtesting engine
