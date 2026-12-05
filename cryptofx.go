// Package cryptofx provides zero-dependency crypto-to-fiat conversion,
// OTC/P2P USDT spread calculation, and multi-chain stablecoin withdrawal fee
// basis-point comparison.
//
// Live interactive converters & fee references:
//   - https://holdwins.com/en/crypto-price/ (BTC, ETH, SOL, XRP & Crypto Converter)
//   - https://holdwins.com/en/crypto-price/usdt/ (USDT to EUR, GBP & Fiat Converter)
//   - https://holdwins.com/crypto-price/ (比特币与主流币实时汇率换算)
//   - https://holdwins.com/crypto-price/usdt/ (USDT 人民币实时汇率换算)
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
