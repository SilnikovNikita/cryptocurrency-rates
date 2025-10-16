package provider

import (
	"context"
	"cryptocurrency_rates/services/entities"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	pkgdomain "cryptocurrency_rates/pkg/models"
)

type ClientApi struct {
	apiKey  string
	baseUrl string
}

func NewClientAPI(apiKey string, baseUrl string) (*ClientApi, error) {
	if apiKey == "" || baseUrl == "" {
		return nil, errors.New("apiKey, baseUrl are required")
	}
	return &ClientApi{
		apiKey:  apiKey,
		baseUrl: baseUrl,
	}, nil
}

func (c *ClientApi) FetchCurrencies(ctx context.Context, currencies []string) ([]entities.Currency, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	if len(currencies) == 0 {
		return nil, errors.New("currencies should not be empty")
	}

	req, err := c.createRequest(ctx, currencies)
	if err != nil {
		return nil, fmt.Errorf("error create request: %w", err)
	}

	body, err := c.executeRequest(req)
	if err != nil {
		return nil, fmt.Errorf("error execute request: %w", err)
	}

	return c.parseResponse(body)
}

func (c *ClientApi) createRequest(ctx context.Context, currencies []string) (*http.Request, error) {
	params := url.Values{}
	params.Add("groups", "ID,VALUE,CURRENT_DAY,CURRENT_HOUR")
	params.Add("apply_mapping", "true")
	params.Add("instruments", strings.Join(currencies, ","))
	params.Add("market", "cadli")

	fullUrl := fmt.Sprintf("%s?%s", c.baseUrl, params.Encode())

	req, err := http.NewRequest("GET", fullUrl, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}
	req.Header.Add("Authorization", "Bearer "+c.apiKey)
	return req.WithContext(ctx), nil
}

func (c *ClientApi) executeRequest(req *http.Request) ([]byte, error) {
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error execute request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading response body: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, c.handleErrorResponse(resp.StatusCode, body)
	}

	return body, nil
}

func (c *ClientApi) parseResponse(body []byte) ([]entities.Currency, error) {
	var response pkgdomain.APIResponse
	err := json.Unmarshal(body, &response)
	if err != nil {
		return nil, fmt.Errorf("error unmarshalling response body: %w", err)
	}
	var dataCurrency []entities.Currency
	for _, data := range response.Data {
		timestamp := time.Unix(data.VALUE_LAST_UPDATE_TS, 0).Format("2006-01-02 15:04:05-07")
		dataValue := entities.Currency{
			Symbol:                      data.INSTRUMENT,
			Price:                       data.VALUE,
			Timestamp:                   timestamp,
			CurrentDayLow:               data.CURRENT_DAY_LOW,
			CurrentDayHigh:              data.CURRENT_DAY_HIGH,
			CurrentHourChangePercentage: data.CURRENT_HOUR_CHANGE_PERCENTAGE,
		}
		dataCurrency = append(dataCurrency, dataValue)
	}
	return dataCurrency, nil
}

func (c *ClientApi) handleErrorResponse(statusCode int, body []byte) error {
	var errorResponse struct {
		Data struct{} `json:"Data"`
		Err  struct {
			Type      int    `json:"type"`
			Message   string `json:"message"`
			OtherInfo struct {
				Param string `json:"param"`
			} `json:"other_info"`
		} `json:"Err"`
	}
	if err := json.Unmarshal(body, &errorResponse); err == nil && errorResponse.Err.Message != "" {
		errorMsg := fmt.Sprintf("status: %s", statusCode)
		if errorResponse.Err.Message != "" {
			errorMsg += fmt.Sprintf(", message: %s", errorResponse.Err.Message)
		}
		if errorResponse.Err.Type != 0 {
			errorMsg += fmt.Sprintf(", type: %d", errorResponse.Err.Type)
		}
		if errorResponse.Err.OtherInfo.Param != "" {
			errorMsg += fmt.Sprintf(", param: %s", errorResponse.Err.OtherInfo.Param)
		}
		return fmt.Errorf("API error: %s", errorMsg)
	}

	return fmt.Errorf("bad status: %d", statusCode)
}
