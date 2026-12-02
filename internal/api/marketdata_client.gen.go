// Code generated from api/specs/market-data-api.json; DO NOT EDIT.

package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"github.com/alpacahq/cli/internal/client"
)

// MarketDataClient provides typed methods for the MarketData API.
type MarketDataClient struct {
	Raw     *client.Client
	baseURL string
}

func NewMarketDataClient(raw *client.Client) *MarketDataClient {
	return &MarketDataClient{Raw: raw, baseURL: raw.DataURL}
}

// CorporateActions — Corporate actions
func (c *MarketDataClient) CorporateActions(params url.Values) (*CorporateActionsResp, error) {
	return unmarshal[CorporateActionsResp](c.Raw.Do("GET", c.baseURL, "/v1/corporate-actions", params, nil))
}

// SubscribeToCorporateActionsEventsSSE — Subscribe to Corporate Actions Events (SSE)
func (c *MarketDataClient) SubscribeToCorporateActionsEventsSSE(params url.Values, headers http.Header) (json.RawMessage, error) {
	return c.Raw.DoWithHeaders("GET", c.baseURL, "/v1beta1/events/corporate-actions", params, headers, nil)
}

// FixedIncomeLatestPrices — Latest prices
func (c *MarketDataClient) FixedIncomeLatestPrices(params url.Values) (*FixedIncomeLatestPricesResp, error) {
	return unmarshal[FixedIncomeLatestPricesResp](c.Raw.Do("GET", c.baseURL, "/v1beta1/fixed_income/latest/prices", params, nil))
}

// FixedIncomeLatestQuotes — Latest quotes
func (c *MarketDataClient) FixedIncomeLatestQuotes(params url.Values) (*FixedIncomeLatestQuotesResp, error) {
	return unmarshal[FixedIncomeLatestQuotesResp](c.Raw.Do("GET", c.baseURL, "/v1beta1/fixed_income/latest/quotes", params, nil))
}

// Logos — Logos
func (c *MarketDataClient) Logos(Symbol string, params url.Values) (json.RawMessage, error) {
	return c.Raw.Do("GET", c.baseURL, fmt.Sprintf("/v1beta1/logos/%s", url.PathEscape(Symbol)), params, nil)
}

// News — News articles
func (c *MarketDataClient) News(params url.Values) (*NewsResp, error) {
	return unmarshal[NewsResp](c.Raw.Do("GET", c.baseURL, "/v1beta1/news", params, nil))
}

// OptionBars — Historical bars
func (c *MarketDataClient) OptionBars(params url.Values) (*OptionBarsResp, error) {
	return unmarshal[OptionBarsResp](c.Raw.Do("GET", c.baseURL, "/v1beta1/options/bars", params, nil))
}

// OptionMetaConditions — Condition codes
func (c *MarketDataClient) OptionMetaConditions(Ticktype string) (json.RawMessage, error) {
	return c.Raw.Do("GET", c.baseURL, fmt.Sprintf("/v1beta1/options/meta/conditions/%s", url.PathEscape(Ticktype)), nil, nil)
}

// OptionMetaExchanges — Exchange codes
func (c *MarketDataClient) OptionMetaExchanges() (json.RawMessage, error) {
	return c.Raw.Do("GET", c.baseURL, "/v1beta1/options/meta/exchanges", nil, nil)
}

// OptionLatestQuotes — Latest quotes
func (c *MarketDataClient) OptionLatestQuotes(params url.Values) (*OptionLatestQuotesResp, error) {
	return unmarshal[OptionLatestQuotesResp](c.Raw.Do("GET", c.baseURL, "/v1beta1/options/quotes/latest", params, nil))
}

// OptionSnapshots — Snapshots
func (c *MarketDataClient) OptionSnapshots(params url.Values) (*OptionSnapshotsResp, error) {
	return unmarshal[OptionSnapshotsResp](c.Raw.Do("GET", c.baseURL, "/v1beta1/options/snapshots", params, nil))
}

// OptionChain — Option chain
func (c *MarketDataClient) OptionChain(UnderlyingSymbol string, params url.Values) (*OptionSnapshotsResp, error) {
	return unmarshal[OptionSnapshotsResp](c.Raw.Do("GET", c.baseURL, fmt.Sprintf("/v1beta1/options/snapshots/%s", url.PathEscape(UnderlyingSymbol)), params, nil))
}

// OptionTrades — Historical trades
func (c *MarketDataClient) OptionTrades(params url.Values) (*OptionTradesResp, error) {
	return unmarshal[OptionTradesResp](c.Raw.Do("GET", c.baseURL, "/v1beta1/options/trades", params, nil))
}

// OptionLatestTrades — Latest trades
func (c *MarketDataClient) OptionLatestTrades(params url.Values) (*OptionLatestTradesResp, error) {
	return unmarshal[OptionLatestTradesResp](c.Raw.Do("GET", c.baseURL, "/v1beta1/options/trades/latest", params, nil))
}

// MostActives — Most active stocks
func (c *MarketDataClient) MostActives(params url.Values) (*MostActivesResp, error) {
	return unmarshal[MostActivesResp](c.Raw.Do("GET", c.baseURL, "/v1beta1/screener/stocks/most-actives", params, nil))
}

// Movers — Top market movers
func (c *MarketDataClient) Movers(MarketType string, params url.Values) (*MoversResp, error) {
	return unmarshal[MoversResp](c.Raw.Do("GET", c.baseURL, fmt.Sprintf("/v1beta1/screener/%s/movers", url.PathEscape(MarketType)), params, nil))
}

// CryptoBars — Historical bars
func (c *MarketDataClient) CryptoBars(Loc string, params url.Values) (*CryptoBarsResp, error) {
	return unmarshal[CryptoBarsResp](c.Raw.Do("GET", c.baseURL, fmt.Sprintf("/v1beta3/crypto/%s/bars", url.PathEscape(Loc)), params, nil))
}

// CryptoLatestBars — Latest bars
func (c *MarketDataClient) CryptoLatestBars(Loc string, params url.Values) (*CryptoLatestBarsResp, error) {
	return unmarshal[CryptoLatestBarsResp](c.Raw.Do("GET", c.baseURL, fmt.Sprintf("/v1beta3/crypto/%s/latest/bars", url.PathEscape(Loc)), params, nil))
}

// CryptoLatestOrderbooks — Latest orderbook
func (c *MarketDataClient) CryptoLatestOrderbooks(Loc string, params url.Values) (*CryptoLatestOrderbooksResp, error) {
	return unmarshal[CryptoLatestOrderbooksResp](c.Raw.Do("GET", c.baseURL, fmt.Sprintf("/v1beta3/crypto/%s/latest/orderbooks", url.PathEscape(Loc)), params, nil))
}

// CryptoLatestQuotes — Latest quotes
func (c *MarketDataClient) CryptoLatestQuotes(Loc string, params url.Values) (*CryptoLatestQuotesResp, error) {
	return unmarshal[CryptoLatestQuotesResp](c.Raw.Do("GET", c.baseURL, fmt.Sprintf("/v1beta3/crypto/%s/latest/quotes", url.PathEscape(Loc)), params, nil))
}

// CryptoLatestTrades — Latest trades
func (c *MarketDataClient) CryptoLatestTrades(Loc string, params url.Values) (*CryptoLatestTradesResp, error) {
	return unmarshal[CryptoLatestTradesResp](c.Raw.Do("GET", c.baseURL, fmt.Sprintf("/v1beta3/crypto/%s/latest/trades", url.PathEscape(Loc)), params, nil))
}

// CryptoQuotes — Historical quotes
func (c *MarketDataClient) CryptoQuotes(Loc string, params url.Values) (*CryptoQuotesResp, error) {
	return unmarshal[CryptoQuotesResp](c.Raw.Do("GET", c.baseURL, fmt.Sprintf("/v1beta3/crypto/%s/quotes", url.PathEscape(Loc)), params, nil))
}

// CryptoSnapshots — Snapshots
func (c *MarketDataClient) CryptoSnapshots(Loc string, params url.Values) (*CryptoSnapshotsResp, error) {
	return unmarshal[CryptoSnapshotsResp](c.Raw.Do("GET", c.baseURL, fmt.Sprintf("/v1beta3/crypto/%s/snapshots", url.PathEscape(Loc)), params, nil))
}

// CryptoTrades — Historical trades
func (c *MarketDataClient) CryptoTrades(Loc string, params url.Values) (*CryptoTradesResp, error) {
	return unmarshal[CryptoTradesResp](c.Raw.Do("GET", c.baseURL, fmt.Sprintf("/v1beta3/crypto/%s/trades", url.PathEscape(Loc)), params, nil))
}

// StockAuctions — Historical auctions
func (c *MarketDataClient) StockAuctions(params url.Values, headers http.Header) (*StockAuctionsResp, error) {
	return unmarshal[StockAuctionsResp](c.Raw.DoWithHeaders("GET", c.baseURL, "/v2/stocks/auctions", params, headers, nil))
}

// StockBars — Historical bars
func (c *MarketDataClient) StockBars(params url.Values, headers http.Header) (*StockBarsResp, error) {
	return unmarshal[StockBarsResp](c.Raw.DoWithHeaders("GET", c.baseURL, "/v2/stocks/bars", params, headers, nil))
}

// StockLatestBars — Latest bars
func (c *MarketDataClient) StockLatestBars(params url.Values, headers http.Header) (*StockLatestBarsResp, error) {
	return unmarshal[StockLatestBarsResp](c.Raw.DoWithHeaders("GET", c.baseURL, "/v2/stocks/bars/latest", params, headers, nil))
}

// StockMetaConditions — Condition codes
func (c *MarketDataClient) StockMetaConditions(Ticktype string, params url.Values, headers http.Header) (json.RawMessage, error) {
	return c.Raw.DoWithHeaders("GET", c.baseURL, fmt.Sprintf("/v2/stocks/meta/conditions/%s", url.PathEscape(Ticktype)), params, headers, nil)
}

// StockMetaExchanges — Exchange codes
func (c *MarketDataClient) StockMetaExchanges(headers http.Header) (json.RawMessage, error) {
	return c.Raw.DoWithHeaders("GET", c.baseURL, "/v2/stocks/meta/exchanges", nil, headers, nil)
}

// StockQuotes — Historical quotes
func (c *MarketDataClient) StockQuotes(params url.Values, headers http.Header) (*StockQuotesResp, error) {
	return unmarshal[StockQuotesResp](c.Raw.DoWithHeaders("GET", c.baseURL, "/v2/stocks/quotes", params, headers, nil))
}

// StockLatestQuotes — Latest quotes
func (c *MarketDataClient) StockLatestQuotes(params url.Values, headers http.Header) (*StockLatestQuotesResp, error) {
	return unmarshal[StockLatestQuotesResp](c.Raw.DoWithHeaders("GET", c.baseURL, "/v2/stocks/quotes/latest", params, headers, nil))
}

// StockSnapshots — Snapshots
func (c *MarketDataClient) StockSnapshots(params url.Values, headers http.Header) (json.RawMessage, error) {
	return c.Raw.DoWithHeaders("GET", c.baseURL, "/v2/stocks/snapshots", params, headers, nil)
}

// StockTrades — Historical trades
func (c *MarketDataClient) StockTrades(params url.Values, headers http.Header) (*StockTradesResp, error) {
	return unmarshal[StockTradesResp](c.Raw.DoWithHeaders("GET", c.baseURL, "/v2/stocks/trades", params, headers, nil))
}

// StockLatestTrades — Latest trades
func (c *MarketDataClient) StockLatestTrades(params url.Values, headers http.Header) (*StockLatestTradesResp, error) {
	return unmarshal[StockLatestTradesResp](c.Raw.DoWithHeaders("GET", c.baseURL, "/v2/stocks/trades/latest", params, headers, nil))
}

// StockAuctionSingle — Historical auctions (single)
func (c *MarketDataClient) StockAuctionSingle(Symbol string, params url.Values, headers http.Header) (*StockAuctionsRespSingle, error) {
	return unmarshal[StockAuctionsRespSingle](c.Raw.DoWithHeaders("GET", c.baseURL, fmt.Sprintf("/v2/stocks/%s/auctions", url.PathEscape(Symbol)), params, headers, nil))
}

// StockBarSingle — Historical bars (single symbol)
func (c *MarketDataClient) StockBarSingle(Symbol string, params url.Values, headers http.Header) (*StockBarsRespSingle, error) {
	return unmarshal[StockBarsRespSingle](c.Raw.DoWithHeaders("GET", c.baseURL, fmt.Sprintf("/v2/stocks/%s/bars", url.PathEscape(Symbol)), params, headers, nil))
}

// StockLatestBarSingle — Latest bar (single symbol)
func (c *MarketDataClient) StockLatestBarSingle(Symbol string, params url.Values, headers http.Header) (*StockLatestBarsRespSingle, error) {
	return unmarshal[StockLatestBarsRespSingle](c.Raw.DoWithHeaders("GET", c.baseURL, fmt.Sprintf("/v2/stocks/%s/bars/latest", url.PathEscape(Symbol)), params, headers, nil))
}

// StockQuoteSingle — Historical quotes (single symbol)
func (c *MarketDataClient) StockQuoteSingle(Symbol string, params url.Values, headers http.Header) (*StockQuotesRespSingle, error) {
	return unmarshal[StockQuotesRespSingle](c.Raw.DoWithHeaders("GET", c.baseURL, fmt.Sprintf("/v2/stocks/%s/quotes", url.PathEscape(Symbol)), params, headers, nil))
}

// StockLatestQuoteSingle — Latest quote (single symbol)
func (c *MarketDataClient) StockLatestQuoteSingle(Symbol string, params url.Values, headers http.Header) (*StockLatestQuotesRespSingle, error) {
	return unmarshal[StockLatestQuotesRespSingle](c.Raw.DoWithHeaders("GET", c.baseURL, fmt.Sprintf("/v2/stocks/%s/quotes/latest", url.PathEscape(Symbol)), params, headers, nil))
}

// StockSnapshotSingle — Snapshot (single symbol)
func (c *MarketDataClient) StockSnapshotSingle(Symbol string, params url.Values, headers http.Header) (json.RawMessage, error) {
	return c.Raw.DoWithHeaders("GET", c.baseURL, fmt.Sprintf("/v2/stocks/%s/snapshot", url.PathEscape(Symbol)), params, headers, nil)
}

// StockTradeSingle — Historical trades (single symbol)
func (c *MarketDataClient) StockTradeSingle(Symbol string, params url.Values, headers http.Header) (*StockTradesRespSingle, error) {
	return unmarshal[StockTradesRespSingle](c.Raw.DoWithHeaders("GET", c.baseURL, fmt.Sprintf("/v2/stocks/%s/trades", url.PathEscape(Symbol)), params, headers, nil))
}

// StockLatestTradeSingle — Latest trade (single symbol)
func (c *MarketDataClient) StockLatestTradeSingle(Symbol string, params url.Values, headers http.Header) (*StockLatestTradesRespSingle, error) {
	return unmarshal[StockLatestTradesRespSingle](c.Raw.DoWithHeaders("GET", c.baseURL, fmt.Sprintf("/v2/stocks/%s/trades/latest", url.PathEscape(Symbol)), params, headers, nil))
}

// StockV3Bars — Historical bars
func (c *MarketDataClient) StockV3Bars(Feed string, params url.Values) (*StockV3BarsResp, error) {
	return unmarshal[StockV3BarsResp](c.Raw.Do("GET", c.baseURL, fmt.Sprintf("/v3/stocks/%s/bars", url.PathEscape(Feed)), params, nil))
}

// StockV3LatestBars — Latest bars
func (c *MarketDataClient) StockV3LatestBars(Feed string, params url.Values) (*StockV3LatestBarsResp, error) {
	return unmarshal[StockV3LatestBarsResp](c.Raw.Do("GET", c.baseURL, fmt.Sprintf("/v3/stocks/%s/latest/bars", url.PathEscape(Feed)), params, nil))
}

// StockV3LatestQuotes — Latest quotes
func (c *MarketDataClient) StockV3LatestQuotes(Feed string, params url.Values) (*StockV3LatestQuotesResp, error) {
	return unmarshal[StockV3LatestQuotesResp](c.Raw.Do("GET", c.baseURL, fmt.Sprintf("/v3/stocks/%s/latest/quotes", url.PathEscape(Feed)), params, nil))
}

// StockV3LatestTrades — Latest trades
func (c *MarketDataClient) StockV3LatestTrades(Feed string, params url.Values) (*StockV3LatestTradesResp, error) {
	return unmarshal[StockV3LatestTradesResp](c.Raw.Do("GET", c.baseURL, fmt.Sprintf("/v3/stocks/%s/latest/trades", url.PathEscape(Feed)), params, nil))
}

// StockV3Quotes — Historical quotes
func (c *MarketDataClient) StockV3Quotes(Feed string, params url.Values) (*StockV3QuotesResp, error) {
	return unmarshal[StockV3QuotesResp](c.Raw.Do("GET", c.baseURL, fmt.Sprintf("/v3/stocks/%s/quotes", url.PathEscape(Feed)), params, nil))
}

// StockV3Snapshots — Snapshots
func (c *MarketDataClient) StockV3Snapshots(Feed string, params url.Values) (*StockV3SnapshotsResp, error) {
	return unmarshal[StockV3SnapshotsResp](c.Raw.Do("GET", c.baseURL, fmt.Sprintf("/v3/stocks/%s/snapshots", url.PathEscape(Feed)), params, nil))
}

// StockV3Trades — Historical trades
func (c *MarketDataClient) StockV3Trades(Feed string, params url.Values) (*StockV3TradesResp, error) {
	return unmarshal[StockV3TradesResp](c.Raw.Do("GET", c.baseURL, fmt.Sprintf("/v3/stocks/%s/trades", url.PathEscape(Feed)), params, nil))
}
