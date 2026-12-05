"""Zero-dependency Decimal math for crypto-to-fiat conversion, P2P spread, and network fees."""
from __future__ import annotations

from dataclasses import dataclass
from decimal import Decimal, ROUND_HALF_UP
from typing import Dict, List, Union

NumberLike = Union[str, int, float, Decimal]

REFERENCE_FIAT_PER_USD: Dict[str, Decimal] = {
    "USD": Decimal("1"),
    "EUR": Decimal("0.9350"),
    "GBP": Decimal("0.7880"),
    "CNY": Decimal("7.2450"),
    "CAD": Decimal("1.4020"),
    "AUD": Decimal("1.5380"),
    "JPY": Decimal("151.40"),
    "HKD": Decimal("7.7820"),
    "SGD": Decimal("1.3440"),
}

DEFAULT_USDT_NETWORK_FEES: Dict[str, Decimal] = {
    "BEP20": Decimal("0.01"),
    "opBNB": Decimal("0.00"),
    "Arbitrum": Decimal("0.10"),
    "Optimism": Decimal("0.10"),
    "Polygon": Decimal("0.035"),
    "Solana": Decimal("0.22"),
    "ERC20": Decimal("0.60"),
    "TRC20": Decimal("2.00"),
}


def _d(val: NumberLike) -> Decimal:
    if isinstance(val, Decimal):
        return val
    return Decimal(str(val))


@dataclass(frozen=True)
class ConversionQuote:
    symbol: str
    quantity: Decimal
    usd_price: Decimal
    usd_value: Decimal
    fiat_code: str
    fx_rate_per_usd: Decimal
    fiat_value: Decimal
    net_fiat_after_fee: Decimal


@dataclass(frozen=True)
class P2PSpreadQuote:
    fiat_code: str
    mid_fx_rate: Decimal
    p2p_quote_rate: Decimal
    spread_per_usdt: Decimal
    spread_pct: Decimal
    spread_bps: Decimal
    usdt_received_for_1000_fiat: Decimal


@dataclass(frozen=True)
class NetworkFeeRow:
    network: str
    fee_usdt: Decimal
    net_received_usdt: Decimal
    cost_bps: Decimal


def convert_crypto_fiat(
    quantity: NumberLike,
    usd_price: NumberLike,
    fiat_code: str = "EUR",
    fx_rate_per_usd: NumberLike | None = None,
    trading_fee_rate: NumberLike = "0.001",
    rebate_rate: NumberLike = "0.20",
    symbol: str = "BTC",
) -> ConversionQuote:
    """Convert a crypto quantity into USD and target fiat, including fee & rebate net value."""
    qty = _d(quantity)
    px = _d(usd_price)
    if qty < 0 or px <= 0:
        raise ValueError("quantity must be >= 0 and usd_price must be > 0")
    code = fiat_code.strip().upper()
    fx = _d(fx_rate_per_usd) if fx_rate_per_usd is not None else REFERENCE_FIAT_PER_USD.get(code)
    if fx is None or fx <= 0:
        raise ValueError(f"Unknown or non-positive fx_rate_per_usd for {code}")
    fee = _d(trading_fee_rate) * (Decimal("1") - _d(rebate_rate))
    usd_val = qty * px
    fiat_val = usd_val * fx
    net_fiat = fiat_val * (Decimal("1") - fee)
    return ConversionQuote(
        symbol=symbol.strip().upper(),
        quantity=qty,
        usd_price=px,
        usd_value=usd_val.quantize(Decimal("0.01"), rounding=ROUND_HALF_UP),
        fiat_code=code,
        fx_rate_per_usd=fx,
        fiat_value=fiat_val.quantize(Decimal("0.01"), rounding=ROUND_HALF_UP),
        net_fiat_after_fee=net_fiat.quantize(Decimal("0.01"), rounding=ROUND_HALF_UP),
    )


def analyze_p2p_spread(
    mid_fx_rate: NumberLike,
    p2p_quote_rate: NumberLike,
    fiat_code: str = "CNY",
) -> P2PSpreadQuote:
    """Measure OTC/P2P USDT quote premium or discount vs. mid-market USD FX in % and bps."""
    mid = _d(mid_fx_rate)
    p2p = _d(p2p_quote_rate)
    if mid <= 0 or p2p <= 0:
        raise ValueError("FX rates must be > 0")
    diff = p2p - mid
    pct = (diff / mid) * Decimal("100")
    bps = pct * Decimal("100")
    usdt_per_1k = Decimal("1000") / p2p
    return P2PSpreadQuote(
        fiat_code=fiat_code.strip().upper(),
        mid_fx_rate=mid,
        p2p_quote_rate=p2p,
        spread_per_usdt=diff.quantize(Decimal("0.0001"), rounding=ROUND_HALF_UP),
        spread_pct=pct.quantize(Decimal("0.01"), rounding=ROUND_HALF_UP),
        spread_bps=bps.quantize(Decimal("0.1"), rounding=ROUND_HALF_UP),
        usdt_received_for_1000_fiat=usdt_per_1k.quantize(Decimal("0.01"), rounding=ROUND_HALF_UP),
    )


def compare_usdt_network_fees(
    transfer_usdt: NumberLike,
    network_fees: Dict[str, NumberLike] | None = None,
) -> List[NetworkFeeRow]:
    """Rank USDT withdrawal networks by effective basis-point cost for a given transfer size."""
    amt = _d(transfer_usdt)
    if amt <= 0:
        raise ValueError("transfer_usdt must be > 0")
    source = network_fees if network_fees is not None else DEFAULT_USDT_NETWORK_FEES
    rows: List[NetworkFeeRow] = []
    for net, raw_fee in source.items():
        fee = _d(raw_fee)
        net_rec = max(Decimal("0"), amt - fee)
        bps = ((fee / amt) * Decimal("10000")).quantize(Decimal("0.01"), rounding=ROUND_HALF_UP)
        rows.append(NetworkFeeRow(network=net, fee_usdt=fee, net_received_usdt=net_rec, cost_bps=bps))
    rows.sort(key=lambda r: r.fee_usdt)
    return rows


__all__ = [
    "REFERENCE_FIAT_PER_USD",
    "DEFAULT_USDT_NETWORK_FEES",
    "ConversionQuote",
    "P2PSpreadQuote",
    "NetworkFeeRow",
    "convert_crypto_fiat",
    "analyze_p2p_spread",
    "compare_usdt_network_fees",
]
