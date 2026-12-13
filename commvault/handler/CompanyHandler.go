package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
)

func CompanyUpdate(rpoinmin string, slaInMinutes string, id string) {
}

func CompanyCreate(createCompanyReq CreateCompanyReq, companyID int) (*ApiCreateCompanyResp, error) {
	companyCreateJSON, err := json.Marshal(createCompanyReq)
	if err != nil {
		return nil, fmt.Errorf("encode company creation request: %w", err)
	}
	url := os.Getenv("CV_CSIP") + "/Organization"
	token := os.Getenv("AuthToken")
	respBody, err := makeHttpRequestErr(url, http.MethodPost, JSON, companyCreateJSON, JSON, token, companyID)
	if err != nil {
		return nil, fmt.Errorf("company creation request failed: %w", err)
	}
	var apiCreateCompanyResp ApiCreateCompanyResp
	if err := json.Unmarshal(respBody, &apiCreateCompanyResp); err != nil {
		return nil, fmt.Errorf("decode company creation response: %w", err)
	}
	return &apiCreateCompanyResp, nil
}

func CompanyDeactivate(id string) error {
	url := os.Getenv("CV_CSIP") + "/Organization/" + id + "/action/deactivate"
	token := os.Getenv("AuthToken")
	var deactivateCompany DeactivateCompany
	deactivateCompany.DeactivateOptions.DisableBackup = true
	deactivateCompany.DeactivateOptions.DisableLogin = true
	deactivateCompany.DeactivateOptions.DisableRestore = true
	companyDeactivateJSON, err := json.Marshal(deactivateCompany)
	if err != nil {
		return fmt.Errorf("encode company deactivation request: %w", err)
	}
	respBody, err := makeHttpRequestErr(url, http.MethodPost, JSON, companyDeactivateJSON, JSON, token, 0)
	if err != nil {
		return fmt.Errorf("company deactivation request failed: %w", err)
	}
	var resp struct {
		Response *companyOperationResponse `json:"response"`
	}
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return fmt.Errorf("decode company deactivation response: %w", err)
	}
	if resp.Response == nil {
		return fmt.Errorf("company deactivation response omitted result")
	}
	return resp.Response.check("deactivation")
}

func CompanyDelete(id string) error {
	url := os.Getenv("CV_CSIP") + "/Organization/" + id
	token := os.Getenv("AuthToken")
	respBody, err := makeHttpRequestErr(url, http.MethodDelete, JSON, nil, JSON, token, 0)
	if err != nil {
		return fmt.Errorf("company deletion request failed: %w", err)
	}
	var resp companyOperationResponse
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return fmt.Errorf("decode company deletion response: %w", err)
	}
	return resp.check("deletion")
}

type companyOperationResponse struct {
	ErrorCode    *int   `json:"errorCode"`
	ErrorMessage string `json:"errorMessage"`
	ErrorString  string `json:"errorString"`
}

func (resp companyOperationResponse) check(operation string) error {
	if resp.ErrorCode == nil {
		return fmt.Errorf("company %s response omitted error code", operation)
	}
	message := resp.ErrorMessage
	if message == "" {
		message = resp.ErrorString
	}
	lowerMessage := strings.ToLower(message)
	authorizationRequired := strings.Contains(lowerMessage, "authorization") &&
		(strings.Contains(lowerMessage, "requires") || strings.Contains(lowerMessage, "required"))
	if *resp.ErrorCode != 0 {
		return fmt.Errorf("company %s failed: code %d: %s", operation, *resp.ErrorCode, message)
	}
	if authorizationRequired {
		return fmt.Errorf("company %s requires authorization: %s", operation, message)
	}
	return nil
}
