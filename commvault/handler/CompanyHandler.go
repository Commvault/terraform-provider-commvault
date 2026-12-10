package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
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

func CompanyDeactivate(id string) *ApiCreateCompanyResp {
	url := os.Getenv("CV_CSIP") + "/Organization/" + id + "/action/deactivate"
	token := os.Getenv("AuthToken")
	var deactivateCompany DeactivateCompany
	deactivateCompany.DeactivateOptions.DisableBackup = true
	deactivateCompany.DeactivateOptions.DisableLogin = true
	deactivateCompany.DeactivateOptions.DisableRestore = true
	companyDeactivateJSON, _ := json.Marshal(deactivateCompany)
	respBody := makeHttpRequest(url, http.MethodPost, JSON, companyDeactivateJSON, JSON, token, 0)
	var genericResp ApiCreateCompanyResp
	json.Unmarshal(respBody, &genericResp)
	return &genericResp
}

func CompanyDelete(id string) *GenericResp {
	url := os.Getenv("CV_CSIP") + "/Organization/" + id
	token := os.Getenv("AuthToken")
	respBody := makeHttpRequest(url, http.MethodDelete, JSON, nil, JSON, token, 0)
	var genericResp GenericResp
	json.Unmarshal(respBody, &genericResp)
	return &genericResp
}
