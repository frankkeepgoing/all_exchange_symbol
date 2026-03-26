package exchanges

import (
	"all_exchange_symbol/models"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Bitget struct {
	Name   string
	client *http.Client
}

type BitgetSymbol struct {
	Symbol            string `json:"symbol"`
	BaseCoin          string `json:"baseCoin"`
	QuoteCoin         string `json:"quoteCoin"`
	MinTradeAmount    string `json:"minTradeAmount"`
	MaxTradeAmount    string `json:"maxTradeAmount"`
	TakerFeeRate      string `json:"takerFeeRate"`
	MakerFeeRate      string `json:"makerFeeRate"`
	PricePrecision    string `json:"pricePrecision"`
	QuantityPrecision string `json:"quantityPrecision"`
	Status            string `json:"status"`
}

type BitgetFuturesSymbol struct {
	Symbol              string `json:"symbol"`
	BaseCoin            string `json:"baseCoin"`
	QuoteCoin           string `json:"quoteCoin"`
	BuyLimitPriceRatio  string `json:"buyLimitPriceRatio"`
	SellLimitPriceRatio string `json:"sellLimitPriceRatio"`
	FeeRateUpRatio      string `json:"feeRateUpRatio"`
	MakerFeeRate        string `json:"makerFeeRate"`
	TakerFeeRate        string `json:"takerFeeRate"`
	SymbolStatus        string `json:"symbolStatus"` // v2 API uses symbolStatus
}

func NewBitget() *Bitget {
	return &Bitget{
		Name:   "bitget",
		client: &http.Client{Timeout: 15 * time.Second},
	}
}

func (b *Bitget) GetName() string {
	return b.Name
}

func (b *Bitget) FetchSpotSymbols() ([]models.Symbol, error) {
	// Bitget v2 API
	resp, err := b.client.Get("https://api.bitget.com/api/v2/spot/public/symbols")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result struct {
		Code string         `json:"code"`
		Msg  string         `json:"msg"`
		Data []BitgetSymbol `json:"data"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	if result.Code != "00000" {
		return nil, fmt.Errorf("Bitget spot API error: code=%s msg=%s", result.Code, result.Msg)
	}

	var symbols []models.Symbol
	for _, s := range result.Data {
		if s.Status != "online" {
			continue
		}
		symbols = append(symbols, models.Symbol{
			Exchange:  b.Name,
			Type:      "spot",
			Symbol:    s.Symbol,
			CreatedAt: time.Now(),
		})
	}

	return symbols, nil
}

func (b *Bitget) FetchFuturesSymbols() ([]models.Symbol, error) {
	// Bitget v2 API — USDT-FUTURES
	resp, err := b.client.Get("https://api.bitget.com/api/v2/mix/market/contracts?productType=USDT-FUTURES")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result struct {
		Code string                `json:"code"`
		Msg  string                `json:"msg"`
		Data []BitgetFuturesSymbol `json:"data"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	if result.Code != "00000" {
		return nil, fmt.Errorf("Bitget futures API error: code=%s msg=%s", result.Code, result.Msg)
	}

	var symbols []models.Symbol
	for _, s := range result.Data {
		if s.SymbolStatus != "normal" {
			continue
		}
		symbols = append(symbols, models.Symbol{
			Exchange:  b.Name,
			Type:      "futures",
			Symbol:    s.Symbol,
			CreatedAt: time.Now(),
		})
	}

	return symbols, nil
}
