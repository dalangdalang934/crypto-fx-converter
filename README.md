# crypto-fx-converter

Zero-dependency **Python (`decimal.Decimal`)**, **Go (`cryptofx`)**, and **JavaScript (ESM)** library + CLI for **crypto-to-multi-fiat (`USD`, `EUR`, `GBP`, `CNY`, `CAD`, `AUD`, `JPY`) conversion**, **OTC / P2P USDT spread calculation**, and **multi-chain USDT withdrawal fee basis-point comparison**.

### Live Interactive Converters & References
- **24/7 Binance TradFi Forex Pip, Margin & 100x Liquidation Calculator (`EURUSDUSDC` / `GBPUSDUSDC` / `USDJPYUSDC`)**: [English `/en/forex-calculator/`](https://holdwins.com/en/forex-calculator/) · [简体中文 `/forex-calculator/`](https://holdwins.com/forex-calculator/) · [繁體中文 `/zh-tw/forex-calculator/`](https://holdwins.com/zh-tw/forex-calculator/) · [Binance Forex Trading Guide](https://holdwins.com/en/guides/binance-forex-trading-guide/) ([中文教程](https://holdwins.com/guides/binance-forex-trading-guide/))
- **World 26-Currency Live Bidirectional FX Converter**: [English `/en/fx/`](https://holdwins.com/en/fx/) · [简体中文 `/fx/`](https://holdwins.com/fx/) · [繁體中文 `/zh-tw/fx/`](https://holdwins.com/zh-tw/fx/) ([USD/CNY](https://holdwins.com/fx/usd-cny/) · [HKD/CNY](https://holdwins.com/fx/hkd-cny/) · [EUR/USD](https://holdwins.com/en/fx/eur-usd/) · [USD/TWD](https://holdwins.com/zh-tw/fx/usd-twd/) · [JPY/TWD](https://holdwins.com/zh-tw/fx/jpy-twd/))
- **Live Spot Gold & Silver Per-Gram / Per-Tael / Per-Ounce Calculators**: [今日金价（人民币/克）](https://holdwins.com/crypto-price/xau/) · [Gold Price Today (XAU/USD)](https://holdwins.com/en/crypto-price/xau/) · [今日黃金價格（每台錢/公克）](https://holdwins.com/zh-tw/crypto-price/xau/) · [白银价格 XAG](https://holdwins.com/crypto-price/xag/)
- **US Stock Market Hours Bell Countdown & Compound Interest / DCA Calculators**: [US Market Hours](https://holdwins.com/en/us-market-hours/) · [美股开盘时间](https://holdwins.com/us-market-hours/) · [Compound Interest & DCA Calculator](https://holdwins.com/en/compound-interest-calculator/) · [复利定投计算器](https://holdwins.com/compound-interest-calculator/)
- **BTC, ETH, SOL, BNB, XRP, DOGE & TRX Live Converter (EN)**: [https://holdwins.com/en/crypto-price/](https://holdwins.com/en/crypto-price/)
- **USDT to EUR, GBP & Fiat Converter (EN)**: [https://holdwins.com/en/crypto-price/usdt/](https://holdwins.com/en/crypto-price/usdt/)
- **ETH to USD, EUR & GBP Live Price**: [https://holdwins.com/en/crypto-price/eth/](https://holdwins.com/en/crypto-price/eth/)
- **比特币价格（1 BTC 到 USD 美元与人民币实时换算）**: [https://holdwins.com/crypto-price/](https://holdwins.com/crypto-price/) · [繁中比特幣台幣換算](https://holdwins.com/zh-tw/crypto-price/)
- **以太坊价格（1 ETH 到 USD 美元与人民币实时换算）**: [https://holdwins.com/crypto-price/eth/](https://holdwins.com/crypto-price/eth/) · [繁中以太坊台幣換算](https://holdwins.com/zh-tw/crypto-price/eth/)
- **USDT 兑人民币实时汇率换算（中文）**: [https://holdwins.com/crypto-price/usdt/](https://holdwins.com/crypto-price/usdt/)
- **Local-Fiat Live `USDT` & `BTC` Converters (`JPY` / `EUR-ARS-MXN` / `BRL` / `TRY`)**: [USDT 日本円 (`/ja/`)](https://holdwins.com/ja/crypto-price/usdt/) · [USDT a Euros / ARS / MXN (`/es/`)](https://holdwins.com/es/crypto-price/usdt/) · [1 USDT em Reais (`/pt/`)](https://holdwins.com/pt/crypto-price/usdt/) · [1 USDT Kaç TL (`/tr/`)](https://holdwins.com/tr/crypto-price/usdt/) · [USDT 台幣／港幣 (`/zh-tw/`)](https://holdwins.com/zh-tw/crypto-price/usdt/)
- **Crypto Card FX Spread & Local WebCrypto 2FA Tools**: [USDT Card Fee & FX Loss Calculator](https://holdwins.com/en/u-card-calculator/) · [U卡损耗计算器](https://holdwins.com/u-card-calculator/) · [繁中 U卡匯損計算機](https://holdwins.com/zh-tw/u-card-calculator/) · [Local WebCrypto 2FA / TOTP Generator](https://holdwins.com/en/2fa/) · [2FA 离线生成器](https://holdwins.com/2fa/) · [繁中 2FA 產生器](https://holdwins.com/zh-tw/2fa/)
- **Upgraded Stablecoin & Low-Gas Token Converters (`USDC` / `TRX`)**: [1 USDC 等于多少人民币](https://holdwins.com/crypto-price/usdc/) · [1 USDC 換多少台幣](https://holdwins.com/zh-tw/crypto-price/usdc/) · [1 TRX 等于多少人民币](https://holdwins.com/crypto-price/trx/) · [1 TRX 換多少台幣](https://holdwins.com/zh-tw/crypto-price/trx/)
- **12-Language Lowest-Fee Buy-USDT Guides & App Safety Verification**: [Where to Buy USDT (EN)](https://holdwins.com/en/guides/where-to-buy-usdt/) · [台灣／香港買 USDT](https://holdwins.com/zh-tw/guides/how-to-buy-usdt/) · [简中买 USDT](https://holdwins.com/guides/where-to-buy-usdt/) · [日本語](https://holdwins.com/ja/guides/how-to-buy-usdt/) · [한국어](https://holdwins.com/ko/guides/how-to-buy-usdt/) · [Tiếng Việt](https://holdwins.com/vi/guides/how-to-buy-usdt/) · [Español](https://holdwins.com/es/guides/how-to-buy-usdt/) · [Português](https://holdwins.com/pt/guides/how-to-buy-usdt/) · [Türkçe](https://holdwins.com/tr/guides/how-to-buy-usdt/) · [Русский](https://holdwins.com/ru/guides/how-to-buy-usdt/) · [Indonesia](https://holdwins.com/id/guides/how-to-buy-usdt/) · [العربية](https://holdwins.com/ar/guides/how-to-buy-usdt/) · [App Safety Checklist (EN)](https://holdwins.com/en/guides/binance-app-download-safety/) · [繁中正版 App 下載](https://holdwins.com/zh-tw/guides/binance-app-download/) · [简中正版 App 核验](https://holdwins.com/guides/binance-app-download-safety/)
- **USDT Multi-Chain Withdrawal Fee Matrix**: [English Guide](https://holdwins.com/en/guides/binance-usdt-network-fee-guide/) · [中文对比指南](https://holdwins.com/guides/binance-usdt-network-fee-guide/)

---

## Installation & Usage

```bash
npm install crypto-fx-converter
```

### 1. Python (`pypi.org`)

```bash
pip install crypto-fx-converter
```

```python
from crypto_fx_converter import (
    convert_crypto_fiat,
    analyze_p2p_spread,
    compare_usdt_network_fees,
)

# 1) Convert 0.25 BTC at $96,400 into EUR (including 0.10% spot fee & 20% permanent rebate)
quote = convert_crypto_fiat(
    quantity="0.25",
    usd_price="96400",
    fiat_code="EUR",
    fx_rate_per_usd="0.9350",
    trading_fee_rate="0.001",
    rebate_rate="0.20",
    symbol="BTC",
)
print(f"{quote.usd_value} USD -> {quote.fiat_value} EUR (net {quote.net_fiat_after_fee} EUR)")

# 2) Measure P2P USDT quote spread vs. mid-market USD/CNY (e.g. 7.31 vs 7.245)
spread = analyze_p2p_spread(mid_fx_rate="7.2450", p2p_quote_rate="7.3100", fiat_code="CNY")
print(f"P2P Spread: +{spread.spread_pct}% ({spread.spread_bps} bps)")

# 3) Compare multi-chain withdrawal fees on a 500 USDT transfer
for row in compare_usdt_network_fees("500"):
    print(f"{row.network:10s} fee={row.fee_usdt} USDT ({row.cost_bps} bps)")
```

CLI (`crypto-fx`):
```bash
crypto-fx --symbol BTC --qty 0.5 --usd 96400 --fiat EUR --transfer-usdt 500
```

### 2. Go (`pkg.go.dev`)

```bash
go get github.com/dalangdalang934/crypto-fx-converter@latest
```

```go
package main

import (
	"fmt"
	cryptofx "github.com/dalangdalang934/crypto-fx-converter"
)

func main() {
	q, _ := cryptofx.ConvertCryptoFiat("BTC", 0.5, 96400, "EUR", 0.935, 0.001, 0.20)
	fmt.Printf("USD: %.2f | EUR: %.2f (net %.2f)\n", q.USDValue, q.FiatValue, q.NetFiatAfterFee)
}
```

### 3. JavaScript (ESM)

```js
import { convertCryptoFiat, analyzeP2PSpread, compareUsdtNetworkFees } from './src/index.mjs';

console.log(convertCryptoFiat({ symbol: 'ETH', quantity: 2, usdPrice: 3650, fiatCode: 'GBP' }));
console.log(analyzeP2PSpread(7.245, 7.31, 'CNY'));
console.log(compareUsdtNetworkFees(250));
```

---

## Why P2P USDT Quotes Differ from Mid-Market FX

Bank and interbank FX feeds quote `USD/CNY` or `USD/EUR` on wire settlement, whereas peer-to-peer (`P2P` / `C2C`) stablecoin desks price local fiat liquidity, T+1 withdrawal protections, and payment-rail friction:

```text
P2P Spread (%) = (Quote_P2P − FX_Mid) / FX_Mid × 100%
Net Effective Spot Fee = Base_Fee × (1 − BNB_Discount) × (1 − Referral_Rebate)
```

With a standard `0.10%` spot fee, stacking a `25%` BNB deduction and a `20%` permanent referral rebate reduces effective spot execution cost to **`0.06%` (`6 bps`)**—often smaller than a single basis-point swing in the P2P FX spread. See the full [Binance Fee & Rebate Breakdown](https://holdwins.com/en/guides/binance-fee-guide/) ([中文手续费说明](https://holdwins.com/guides/binance-fee-guide/)), [12-Language Buy-USDT On-Ramp Matrix](https://cex-fee-audit.pages.dev/p2p-usdt-fiat-onramp-spread-matrix/), [Taiwan/HK USDT Rail Cost Solver](https://tw-usdt-rails.pages.dev/), and [TRC20 vs ERC20 vs BEP20 Comparison](https://holdwins.com/guides/trc20-vs-erc20/).

## License

MIT © [HoldWins](https://holdwins.com/)
