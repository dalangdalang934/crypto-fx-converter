"""CLI entrypoint for crypto-fx-converter."""
from __future__ import annotations

import argparse
import json
from . import analyze_p2p_spread, compare_usdt_network_fees, convert_crypto_fiat


def main() -> None:
    parser = argparse.ArgumentParser(description="Crypto-to-fiat & USDT P2P spread calculator")
    parser.add_argument("--symbol", default="BTC", help="Asset ticker (e.g. BTC, ETH, USDT)")
    parser.add_argument("--qty", default="1", help="Asset quantity")
    parser.add_argument("--usd", default="96000", help="USD unit price of asset")
    parser.add_argument("--fiat", default="EUR", help="Target fiat code (EUR, GBP, CNY, CAD, AUD)")
    parser.add_argument("--fx", default=None, help="Optional custom fiat per 1 USD")
    parser.add_argument("--p2p", default=None, help="Optional P2P USDT quote to compute spread")
    parser.add_argument("--transfer-usdt", default=None, help="Optional USDT transfer amount to rank network fees")
    args = parser.parse_args()

    quote = convert_crypto_fiat(
        quantity=args.qty,
        usd_price=args.usd,
        fiat_code=args.fiat,
        fx_rate_per_usd=args.fx,
        symbol=args.symbol,
    )
    out: dict = {
        "symbol": quote.symbol,
        "quantity": str(quote.quantity),
        "usd_value": str(quote.usd_value),
        "fiat_code": quote.fiat_code,
        "fx_rate_per_usd": str(quote.fx_rate_per_usd),
        "fiat_value": str(quote.fiat_value),
        "net_fiat_after_fee": str(quote.net_fiat_after_fee),
    }
    if args.p2p:
        sp = analyze_p2p_spread(quote.fx_rate_per_usd, args.p2p, quote.fiat_code)
        out["p2p_spread"] = {
            "p2p_quote_rate": str(sp.p2p_quote_rate),
            "spread_pct": str(sp.spread_pct),
            "spread_bps": str(sp.spread_bps),
        }
    if args.transfer_usdt:
        out["network_fees"] = [
            {"network": r.network, "fee_usdt": str(r.fee_usdt), "cost_bps": str(r.cost_bps)}
            for r in compare_usdt_network_fees(args.transfer_usdt)
        ]
    print(json.dumps(out, indent=2))


if __name__ == "__main__":
    main()
