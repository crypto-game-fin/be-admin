package requests

import (
	"crypto-gambling-admin/internal/urls"
	"crypto-gambling-admin/utils"
	"fmt"

	"os"

	"github.com/go-resty/resty/v2"

	_ "github.com/joho/godotenv/autoload"
)

type Response struct {
	Data       interface{} `json:"data"`
	Message    string      `json:"message"`
	StatusCode int         `json:"statusCode"`
}

func parseResponse(response string) (error, *Response) {
	var responseObj Response
	parseResponseErr := utils.ParseJSON([]byte(response), &responseObj)
	if parseResponseErr != nil {
		return parseResponseErr, nil
	}
	return nil, &responseObj
}

type IHttpClient interface {
	Get(url string, queryParams map[string]string) (error, *Response, string)
	Post(url string, body interface{}) (error, *Response, string)
}

type HttpClient struct {
	client *resty.Client
}

var (
	accessToken  = ""
	RefreshToken = os.Getenv("ADMIN_REFRESH_TOKEN_PROD")
)

func (h *HttpClient) refreshToken() (bool, error) {
	req := h.client.R()
	req.SetHeader("x-refresh-token", RefreshToken)
	resp, err := req.Post(urls.RefreshTokenPath)

	if err != nil {
		return false, fmt.Errorf("error sending request: %v", err)
	}

	type RefreshTokenResponse struct {
		Data struct {
			UserID       string `json:"userId"`
			PaymentID    string `json:"paymentId"`
			CreditID     string `json:"creditId"`
			RefreshToken string `json:"refreshToken"`
			AccessToken  string `json:"accessToken"`
		} `json:"data"`
		Message    string `json:"message"`
		StatusCode int    `json:"statusCode"`
	}
	var refreshResponse RefreshTokenResponse
	err = utils.ParseJSON([]byte(resp.String()), &refreshResponse)
	if err != nil {
		return false, fmt.Errorf("error parsing response: %v", err)
	}
	if refreshResponse.StatusCode != 200 {
		return false, fmt.Errorf("failed to refresh token, status code: %d, message: %s", refreshResponse.StatusCode, refreshResponse.Message)
	}
	accessToken = refreshResponse.Data.AccessToken
	return true, nil
}

func (h *HttpClient) Get(url string, queryParams map[string]string) (error, *Response, string) {
	req := h.client.R()
	req.SetHeader("Authorization", "Bearer "+accessToken)

	for key, value := range queryParams {
		req.SetQueryParam(key, value)
	}

	resp, err := req.Get(url)
	if err != nil {
		// return "first get Error:", err
		return err, nil, "first get Error"
	}

	if resp.StatusCode() == 401 {
		if _, err := h.refreshToken(); err != nil {
			return err, nil, "refresh token cause Error"
		}

		req.SetHeader("Authorization", "Bearer "+accessToken)
		resp, err = req.Get(url)
		if err != nil {
			return err, nil, "second get Error"
		}
	}

	err, responseObj := parseResponse(resp.String())
	if err != nil {
		return err, nil, "parse response Error"
	}

	err, dataInString := utils.ParseString(responseObj.Data)
	if err != nil {
		return err, nil, "parse data to string Error"
	}

	return nil, responseObj, dataInString
}

func (h *HttpClient) Post(url string, body interface{}) (error, *Response, string) {
	resp, err := h.client.R().
		SetHeader("Authorization", "Bearer "+accessToken).
		SetHeader("Content-Type", "application/json").
		SetBody(body).
		Post(url)

	if err != nil {
		return err, nil, "post first time Error"
	}

	if resp.StatusCode() == 401 {
		if _, err := h.refreshToken(); err != nil {
			return err, nil, "refresh token Error"
		}

		resp, err = h.client.R().
			SetHeader("Authorization", "Bearer "+accessToken).
			SetHeader("Content-Type", "application/json").
			SetBody(body).
			Post(url)

		if err != nil {
			return err, nil, "post second time Error"
		}
	}

	err, responseObj := parseResponse(resp.String())
	if err != nil {
		return err, nil, "parse response Error"
	}

	err, dataInString := utils.ParseString(responseObj.Data)
	if err != nil {
		return err, nil, "parse data to string Error"
	}

	return nil, responseObj, dataInString
}

func NewHttpClient() IHttpClient {
	return &HttpClient{
		client: resty.New(),
	}
}
