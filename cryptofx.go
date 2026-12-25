// Package cryptofx provides zero-dependency crypto-to-fiat conversion,
// OTC/P2P USDT spread calculation, overseas card / crypto-card FX markup
// decomposition, and multi-chain stablecoin withdrawal fee basis-point comparison.
//
// Live interactive converters, 12-locale USDT on-ramp guides & card FX tools:
//   - https://holdwins.com/crypto-price/ (比特币价格：1 BTC 到 USD 美元与人民币实时换算器)
//   - https://holdwins.com/crypto-price/eth/ (以太坊价格：1 ETH 到 USD 美元与人民币实时换算器)
//   - https://holdwins.com/en/crypto-price/ (1 BTC to USD, EUR & GBP Live Bitcoin Calculator)
//   - https://holdwins.com/en/crypto-price/eth/ (1 ETH to USD, EUR & GBP Live Ethereum Calculator)
//   - https://holdwins.com/zh-tw/crypto-price/ (比特幣價格與台幣／港幣即時換算器)
//   - https://holdwins.com/zh-tw/crypto-price/eth/ (1 ETH 換多少台幣即時換算機)
//   - https://holdwins.com/crypto-price/usdt/ (1 USDT 等于多少人民币换算器)
//   - https://holdwins.com/zh-tw/crypto-price/usdt/ (USDT 換台幣／港幣即時計算機)
//   - https://holdwins.com/en/crypto-price/usdt/ (USDT to EUR, GBP & Fiat Converter)
//   - https://holdwins.com/crypto-price/usdc/ (1 USDC 等于多少人民币换算器)
//   - https://holdwins.com/zh-tw/crypto-price/usdc/ (1 USDC 換多少台幣計算機)
//   - https://holdwins.com/crypto-price/trx/ (1 TRX 等于多少人民币换算器)
//   - https://holdwins.com/zh-tw/crypto-price/trx/ (1 TRX 換多少台幣計算機)
//   - https://holdwins.com/u-card-calculator/ (U卡综合损耗与刷卡汇损计算器)
//   - https://holdwins.com/zh-tw/u-card-calculator/ (U卡刷卡損耗與匯損計算機)
//   - https://holdwins.com/en/u-card-calculator/ (Crypto Card Fee & FX Spread Calculator)
//   - https://holdwins.com/en/guides/where-to-buy-usdt/ (Where to Buy USDT With Lowest Fees)
//   - https://holdwins.com/zh-tw/guides/how-to-buy-usdt/ (台灣台幣＆香港港幣買 USDT 最低手續費教學)
//   - https://holdwins.com/guides/where-to-buy-usdt/ (USDT 在哪里买与防冻卡核对步骤)
//   - https://holdwins.com/ja/guides/how-to-buy-usdt/ (USDTの買い方・送金手数料比較)
//   - https://holdwins.com/ko/guides/how-to-buy-usdt/ (USDT 테더 사는법 최저 수수료 가이드)
//   - https://holdwins.com/vi/guides/how-to-buy-usdt/ (Cách mua USDT P2P phí thấp)
//   - https://holdwins.com/es/guides/how-to-buy-usdt/ (Cómo comprar USDT con menor comisión)
//   - https://holdwins.com/pt/guides/how-to-buy-usdt/ (Como comprar USDT via Pix com menor taxa)
//   - https://holdwins.com/tr/guides/how-to-buy-usdt/ (En düşük komisyonla USDT nasıl alınır)
//   - https://holdwins.com/ru/guides/how-to-buy-usdt/ (Как купить USDT с минимальной комиссией)
//   - https://holdwins.com/id/guides/how-to-buy-usdt/ (Cara beli USDT biaya termurah)
//   - https://holdwins.com/ar/guides/how-to-buy-usdt/ (كيفية شراء USDT بأقل رسوم)
//   - https://holdwins.com/en/guides/binance-usdt-network-fee-guide/
package cryptofx

import (
	"errors"
	"math"
	"sort"
	"strings"
)

// ReferenceFiatPerUSD provides baseline mid-market FX rates per 1 USD.
var ReferenceFiatPerUSD = map[string]float64{
	"USD": 1.0,
	"EUR": 0.9350,
	"GBP": 0.7880,
	"CNY": 7.2450,
	"CAD": 1.4020,
	"AUD": 1.5380,
	"JPY": 151.40,
	"HKD": 7.7820,
	"SGD": 1.3440,
}

// DefaultUSDTNetworkFees lists reference USDT withdrawal fees across major chains.
var DefaultUSDTNetworkFees = map[string]float64{
	"opBNB":    0.00,
	"BEP20":    0.01,
	"Polygon":  0.035,
	"Arbitrum": 0.10,
	"Optimism": 0.10,
	"Solana":   0.22,
	"ERC20":    0.60,
	"TRC20":    2.00,
}

// ConversionQuote represents a crypto-to-USD and target-fiat valuation.
type ConversionQuote struct {
	Symbol          string
	Quantity        float64
	USDPrice        float64
	USDValue        float64
	FiatCode        string
	FXRatePerUSD    float64
	FiatValue       float64
	NetFiatAfterFee float64
}

// P2PSpreadQuote quantifies P2P/OTC USDT quote premium or discount vs mid-market FX.
type P2PSpreadQuote struct {
	FiatCode                string
	MidFXRate               float64
	P2PQuoteRate            float64
	SpreadPerUSDT           float64
	SpreadPct               float64
	SpreadBps               float64
	USDTReceivedFor1000Fiat float64
}

// NetworkFeeRow ranks a chain's fixed withdrawal fee as basis points of transfer size.
type NetworkFeeRow struct {
	Network         string
	FeeUSDT         float64
	NetReceivedUSDT float64
	CostBps         float64
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }
func round4(v float64) float64 { return math.Round(v*10000) / 10000 }

// ConvertCryptoFiat converts an asset quantity into USD and target fiat net of trading fees and rebates.
func ConvertCryptoFiat(symbol string, quantity, usdPrice float64, fiatCode string, fxRatePerUSD, tradingFeeRate, rebateRate float64) (ConversionQuote, error) {
	if quantity < 0 || usdPrice <= 0 {
		return ConversionQuote{}, errors.New("quantity must be >= 0 and usdPrice must be > 0")
	}
	code := strings.ToUpper(strings.TrimSpace(fiatCode))
	fx := fxRatePerUSD
	if fx <= 0 {
		fx = ReferenceFiatPerUSD[code]
	}
	if fx <= 0 {
		return ConversionQuote{}, errors.New("positive fxRatePerUSD required")
	}
	netFee := tradingFeeRate * (1.0 - rebateRate)
	rawUSD := quantity * usdPrice
	rawFiat := rawUSD * fx
	return ConversionQuote{
		Symbol:          strings.ToUpper(strings.TrimSpace(symbol)),
		Quantity:        quantity,
		USDPrice:        usdPrice,
		USDValue:        round2(rawUSD),
		FiatCode:        code,
		FXRatePerUSD:    fx,
		FiatValue:       round2(rawFiat),
		NetFiatAfterFee: round2(rawFiat * (1.0 - netFee)),
	}, nil
}

// AnalyzeP2PSpread computes the percentage and basis-point spread of a P2P USDT quote over mid-market FX.
func AnalyzeP2PSpread(midFXRate, p2pQuoteRate float64, fiatCode string) (P2PSpreadQuote, error) {
	if midFXRate <= 0 || p2pQuoteRate <= 0 {
		return P2PSpreadQuote{}, errors.New("midFXRate and p2pQuoteRate must be > 0")
	}
	diff := p2pQuoteRate - midFXRate
	pct := (diff / midFXRate) * 100.0
	return P2PSpreadQuote{
		FiatCode:                strings.ToUpper(strings.TrimSpace(fiatCode)),
		MidFXRate:               midFXRate,
		P2PQuoteRate:            p2pQuoteRate,
		SpreadPerUSDT:           round4(diff),
		SpreadPct:               round2(pct),
		SpreadBps:               math.Round(pct*1000) / 10,
		USDTReceivedFor1000Fiat: round2(1000.0 / p2pQuoteRate),
	}, nil
}

// CompareUSDTNetworkFees returns chains sorted from lowest to highest withdrawal cost in basis points.
func CompareUSDTNetworkFees(transferUSDT float64, customFees map[string]float64) ([]NetworkFeeRow, error) {
	if transferUSDT <= 0 {
		return nil, errors.New("transferUSDT must be > 0")
	}
	src := customFees
	if len(src) == 0 {
		src = DefaultUSDTNetworkFees
	}
	rows := make([]NetworkFeeRow, 0, len(src))
	for net, fee := range src {
		netRec := math.Max(0, transferUSDT-fee)
		rows = append(rows, NetworkFeeRow{
			Network:         net,
			FeeUSDT:         fee,
			NetReceivedUSDT: round4(netRec),
			CostBps:         round2((fee / transferUSDT) * 10000.0),
		})
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].FeeUSDT == rows[j].FeeUSDT {
			return rows[i].Network < rows[j].Network
		}
		return rows[i].FeeUSDT < rows[j].FeeUSDT
	})
	return rows, nil
}


// CardFXQuote breaks down hidden FX spread and processing fees on crypto/fiat card spending.
type CardFXQuote struct {
	SpendFiat       float64
	MidFXPerUSD     float64
	CardFXPerUSD    float64
	ChannelFeePct   float64
	EffectiveUSD    float64
	IdealUSD        float64
	HiddenLossUSD   float64
	AllInLossBps    float64
}

// AnalyzeCardFXSpread computes the total basis-point drag of card FX markup plus channel fees.
func AnalyzeCardFXSpread(spendFiat, midFXPerUSD, cardFXPerUSD, channelFeePct float64) (CardFXQuote, error) {
	if spendFiat <= 0 || midFXPerUSD <= 0 || cardFXPerUSD <= 0 || channelFeePct < 0 {
		return CardFXQuote{}, errors.New("positive spendFiat, midFXPerUSD, and cardFXPerUSD required")
	}
	idealUSD := spendFiat / midFXPerUSD
	chargedUSD := (spendFiat / cardFXPerUSD) * (1.0 + channelFeePct/100.0)
	lossUSD := chargedUSD - idealUSD
	bps := (lossUSD / idealUSD) * 10000.0
	return CardFXQuote{
		SpendFiat:     round2(spendFiat),
		MidFXPerUSD:   midFXPerUSD,
		CardFXPerUSD:  cardFXPerUSD,
		ChannelFeePct: channelFeePct,
		EffectiveUSD:  round2(chargedUSD),
		IdealUSD:      round2(idealUSD),
		HiddenLossUSD: round2(lossUSD),
		AllInLossBps:  math.Round(bps*10) / 10,
	}, nil
}
