package exchanges

import (
	"all_exchange_symbol/models"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type OKX struct {
	Name   string
	client *http.Client
}

type OKXInstrument struct {
	InstType string `json:"instType"`
	InstId   string `json:"instId"`
	State    string `json:"state"`
}

func NewOKX() *OKX {
	return &OKX{
		Name:   "okx",
		client: &http.Client{Timeout: 15 * time.Second},
	}
}

func (o *OKX) GetName() string {
	return o.Name
}

func (o *OKX) FetchSpotSymbols() ([]models.Symbol, error) {
	resp, err := o.client.Get("https://www.okx.com/api/v5/public/instruments?instType=SPOT")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result struct {
		Code string          `json:"code"`
		Msg  string          `json:"msg"`
		Data []OKXInstrument `json:"data"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	if result.Code != "0" {
		return nil, fmt.Errorf("OKX spot API error: code=%s msg=%s", result.Code, result.Msg)
	}

	var symbols []models.Symbol
	for _, s := range result.Data {
		if s.State != "live" {
			continue
		}
		symbols = append(symbols, models.Symbol{
			Exchange:  o.Name,
			Type:      "spot",
			Symbol:    s.InstId,
			CreatedAt: time.Now(),
		})
	}

	return symbols, nil
}

func (o *OKX) FetchFuturesSymbols() ([]models.Symbol, error) {
	resp, err := o.client.Get("https://www.okx.com/api/v5/public/instruments?instType=SWAP")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result struct {
		Code string          `json:"code"`
		Msg  string          `json:"msg"`
		Data []OKXInstrument `json:"data"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	if result.Code != "0" {
		return nil, fmt.Errorf("OKX futures API error: code=%s msg=%s", result.Code, result.Msg)
	}

	var symbols []models.Symbol
	for _, s := range result.Data {
		if s.State != "live" {
			continue
		}
		symbols = append(symbols, models.Symbol{
			Exchange:  o.Name,
			Type:      "futures",
			Symbol:    s.InstId,
			CreatedAt: time.Now(),
		})
	}

	return symbols, nil
}
