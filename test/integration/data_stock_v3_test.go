//go:build integration

package integration

import (
	"testing"
)

func TestDataStockV3Bars(t *testing.T) {
	t.Parallel()
	data, ok := alpacaJSONOrStructuredError(t,
		"data", "stock-v3", "bars",
		"--feed", "xlon",
		"--symbols", "VOD:XLON",
		"--start", daysAgo(30),
		"--end", daysAgo(23),
		"--timeframe", "1Day",
	)
	if !ok {
		return
	}
	requireFields(t, data, "bars")
}

func TestDataStockV3Quotes(t *testing.T) {
	t.Parallel()
	data, ok := alpacaJSONOrStructuredError(t,
		"data", "stock-v3", "quotes",
		"--feed", "euroctp",
		"--symbols", "ENI:XMIL",
		"--start", daysAgo(30),
		"--end", daysAgo(23),
	)
	if !ok {
		return
	}
	requireFields(t, data, "quotes")
}

func TestDataStockV3Trades(t *testing.T) {
	t.Parallel()
	data, ok := alpacaJSONOrStructuredError(t,
		"data", "stock-v3", "trades",
		"--feed", "xetr",
		"--symbols", "BMW:XETR",
		"--start", daysAgo(30),
		"--end", daysAgo(23),
	)
	if !ok {
		return
	}
	requireFields(t, data, "trades")
}

func TestDataStockV3Snapshots(t *testing.T) {
	t.Parallel()
	data, ok := alpacaJSONOrStructuredError(t,
		"data", "stock-v3", "snapshots",
		"--feed", "euroctp",
		"--symbols", "BMW:XETR",
	)
	if !ok {
		return
	}
	requireFields(t, data, "snapshots")
}

func TestDataStockV3LatestBars(t *testing.T) {
	t.Parallel()
	data, ok := alpacaJSONOrStructuredError(t,
		"data", "stock-v3", "latest-bars",
		"--feed", "euroctp",
		"--symbols", "BMW:XETR",
	)
	if !ok {
		return
	}
	requireFields(t, data, "bars")
}

func TestDataStockV3LatestQuotes(t *testing.T) {
	t.Parallel()
	data, ok := alpacaJSONOrStructuredError(t,
		"data", "stock-v3", "latest-quotes",
		"--feed", "xlon",
		"--symbols", "VOD:XLON",
	)
	if !ok {
		return
	}
	requireFields(t, data, "quotes")
}

func TestDataStockV3LatestTrades(t *testing.T) {
	t.Parallel()
	data, ok := alpacaJSONOrStructuredError(t,
		"data", "stock-v3", "latest-trades",
		"--feed", "xetr",
		"--symbols", "BMW:XETR",
	)
	if !ok {
		return
	}
	requireFields(t, data, "trades")
}
