export const REFERENCE_FIAT_PER_USD = Object.freeze({
  USD: 1,
  EUR: 0.935,
  GBP: 0.788,
  CNY: 7.245,
  CAD: 1.402,
  AUD: 1.538,
  JPY: 151.4,
  HKD: 7.782,
  SGD: 1.344,
});

export const DEFAULT_USDT_NETWORK_FEES = Object.freeze({
  BEP20: 0.01,
  opBNB: 0,
  Arbitrum: 0.1,
  Optimism: 0.1,
  Polygon: 0.035,
  Solana: 0.22,
  ERC20: 0.6,
  TRC20: 2.0,
});

export function convertCryptoFiat({
  quantity = 1,
  usdPrice = 1,
  fiatCode = 'EUR',
  fxRatePerUsd,
  tradingFeeRate = 0.001,
  rebateRate = 0.2,
  symbol = 'BTC',
} = {}) {
  const qty = Number(quantity);
  const px = Number(usdPrice);
  if (!(qty >= 0) || !(px > 0)) throw new RangeError('quantity >= 0 and usdPrice > 0 required');
  const code = String(fiatCode).trim().toUpperCase();
  const fx = fxRatePerUsd !== undefined ? Number(fxRatePerUsd) : REFERENCE_FIAT_PER_USD[code];
  if (!(fx > 0)) throw new RangeError(`Positive fxRatePerUsd required for ${code}`);
  const netFee = Number(tradingFeeRate) * (1 - Number(rebateRate));
  const usdValue = Number((qty * px).toFixed(2));
  const fiatValue = Number((qty * px * fx).toFixed(2));
  const netFiatAfterFee = Number((qty * px * fx * (1 - netFee)).toFixed(2));
  return { symbol: String(symbol).toUpperCase(), quantity: qty, usdPrice: px, usdValue, fiatCode: code, fxRatePerUsd: fx, fiatValue, netFiatAfterFee };
}

export function analyzeP2PSpread(midFxRate, p2pQuoteRate, fiatCode = 'CNY') {
  const mid = Number(midFxRate);
  const p2p = Number(p2pQuoteRate);
  if (!(mid > 0) || !(p2p > 0)) throw new RangeError('midFxRate and p2pQuoteRate must be > 0');
  const diff = p2p - mid;
  const spreadPct = Number(((diff / mid) * 100).toFixed(2));
  const spreadBps = Number((spreadPct * 100).toFixed(1));
  return {
    fiatCode: String(fiatCode).toUpperCase(),
    midFxRate: mid,
    p2pQuoteRate: p2p,
    spreadPerUsdt: Number(diff.toFixed(4)),
    spreadPct,
    spreadBps,
    usdtReceivedFor1000Fiat: Number((1000 / p2p).toFixed(2)),
  };
}

export function compareUsdtNetworkFees(transferUsdt, networkFees = DEFAULT_USDT_NETWORK_FEES) {
  const amt = Number(transferUsdt);
  if (!(amt > 0)) throw new RangeError('transferUsdt must be > 0');
  return Object.entries(networkFees)
    .map(([network, fee]) => {
      const feeUsdt = Number(fee);
      return {
        network,
        feeUsdt,
        netReceivedUsdt: Math.max(0, Number((amt - feeUsdt).toFixed(4))),
        costBps: Number(((feeUsdt / amt) * 10000).toFixed(2)),
      };
    })
    .sort((a, b) => a.feeUsdt - b.feeUsdt);
}
