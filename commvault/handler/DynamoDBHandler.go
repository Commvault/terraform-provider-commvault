package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strconv"
)

// CvCreateDynamoDBInstance creates a DynamoDB instance.
// API: (POST) /Instance
func CvCreateDynamoDBInstance(req MsgCreateDynamoDBInstanceRequest) (*MsgCreateDynamoDBInstanceResponse, error) {
	reqBody, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal DynamoDB instance create request: %w", err)
	}
	apiURL := os.Getenv("CV_CSIP") + "/Instance"
	token := os.Getenv("AuthToken")
	respBody, err := makeHttpRequestErr(apiURL, http.MethodPost, JSON, reqBody, JSON, token, 0)
	if err != nil {
		return nil, err
	}
	var resp MsgCreateDynamoDBInstanceResponse
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return nil, fmt.Errorf("parse DynamoDB instance create response: %w", err)
	}
	return &resp, nil
}

// CvGetDynamoDBInstanceProperties fetches DynamoDB instance properties by ID.
// API: (GET) /Instance/{instanceId}
func CvGetDynamoDBInstanceProperties(instanceId string) (*MsgGetDynamoDBInstancePropertiesResponse, error) {
	apiURL := os.Getenv("CV_CSIP") + "/Instance/" + instanceId
	token := os.Getenv("AuthToken")
	respBody, err := makeHttpRequestErr(apiURL, http.MethodGet, JSON, nil, JSON, token, 0)
	if err != nil {
		return nil, err
	}
	var resp MsgGetDynamoDBInstancePropertiesResponse
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return nil, fmt.Errorf("parse DynamoDB instance read response: %w", err)
	}
	return &resp, nil
}

// CvModifyDynamoDBInstance modifies a DynamoDB instance.
// API: (POST) /Instance/{instanceId}
func CvModifyDynamoDBInstance(req MsgModifyDynamoDBInstanceRequest, instanceId string) (*MsgModifyDynamoDBInstanceResponse, error) {
	reqBody, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal DynamoDB instance modify request: %w", err)
	}
	apiURL := os.Getenv("CV_CSIP") + "/Instance/" + instanceId
	token := os.Getenv("AuthToken")
	respBody, err := makeHttpRequestErr(apiURL, http.MethodPost, JSON, reqBody, JSON, token, 0)
	if err != nil {
		return nil, err
	}
	var resp MsgModifyDynamoDBInstanceResponse
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return nil, fmt.Errorf("parse DynamoDB instance modify response: %w", err)
	}
	return &resp, nil
}

// CvDeleteDynamoDBInstance deletes a DynamoDB instance by ID.
// API: (DELETE) /Instance/{instanceId}
func CvDeleteDynamoDBInstance(instanceId string) (*MsgDeleteDynamoDBInstanceResponse, error) {
	apiURL := os.Getenv("CV_CSIP") + "/Instance/" + instanceId
	token := os.Getenv("AuthToken")
	respBody, err := makeHttpRequestErr(apiURL, http.MethodDelete, JSON, nil, JSON, token, 0)
	if err != nil {
		return nil, err
	}
	var resp MsgDeleteDynamoDBInstanceResponse
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return nil, fmt.Errorf("parse DynamoDB instance delete response: %w", err)
	}
	return &resp, nil
}

// CvListDynamoDBSubclients lists the DynamoDB subclients for a given cloud account.
// API: (GET) /Subclient?clientid={clientId}&applicationId=134&instanceId={instanceId}
func CvListDynamoDBSubclients(clientId int, instanceId string) (*MsgDynamoDBSubclientListResponse, error) {
	params := url.Values{}
	params.Set("clientid", strconv.Itoa(clientId))
	params.Set("applicationId", "134")
	params.Set("instanceId", instanceId)
	apiURL := os.Getenv("CV_CSIP") + "/Subclient?" + params.Encode()
	token := os.Getenv("AuthToken")
	respBody, err := makeHttpRequestErr(apiURL, http.MethodGet, JSON, nil, JSON, token, 0)
	if err != nil {
		return nil, err
	}
	var resp MsgDynamoDBSubclientListResponse
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return nil, fmt.Errorf("parse DynamoDB subclient list response: %w", err)
	}
	return &resp, nil
}

// CvCreateDynamoDBSubclient creates a DynamoDB subclient (table group).
// API: (POST) /Subclient
func CvCreateDynamoDBSubclient(req MsgCreateDynamoDBSubclientRequest) (*MsgCreateDynamoDBSubclientResponse, error) {
	reqBody, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal DynamoDB subclient create request: %w", err)
	}
	apiURL := os.Getenv("CV_CSIP") + "/Subclient"
	token := os.Getenv("AuthToken")
	respBody, err := makeHttpRequestErr(apiURL, http.MethodPost, JSON, reqBody, JSON, token, 0)
	if err != nil {
		return nil, err
	}
	var resp MsgCreateDynamoDBSubclientResponse
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return nil, fmt.Errorf("parse DynamoDB subclient create response: %w", err)
	}
	return &resp, nil
}

// CvGetDynamoDBSubclientProperties fetches DynamoDB subclient properties by ID.
// API: (GET) /Subclient/{subclientId}
func CvGetDynamoDBSubclientProperties(subclientId string) (*MsgGetDynamoDBSubclientPropertiesResponse, error) {
	apiURL := os.Getenv("CV_CSIP") + "/Subclient/" + subclientId
	token := os.Getenv("AuthToken")
	respBody, err := makeHttpRequestErr(apiURL, http.MethodGet, JSON, nil, JSON, token, 0)
	if err != nil {
		return nil, err
	}
	var resp MsgGetDynamoDBSubclientPropertiesResponse
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return nil, fmt.Errorf("parse DynamoDB subclient read response: %w", err)
	}
	return &resp, nil
}

// CvModifyDynamoDBSubclient modifies a DynamoDB subclient.
// API: (POST) /Subclient/{subclientId}
func CvModifyDynamoDBSubclient(req MsgModifyDynamoDBSubclientRequest, subclientId string) (*MsgModifyDynamoDBSubclientResponse, error) {
	reqBody, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal DynamoDB subclient modify request: %w", err)
	}
	apiURL := os.Getenv("CV_CSIP") + "/Subclient/" + subclientId
	token := os.Getenv("AuthToken")
	respBody, err := makeHttpRequestErr(apiURL, http.MethodPost, JSON, reqBody, JSON, token, 0)
	if err != nil {
		return nil, err
	}
	var resp MsgModifyDynamoDBSubclientResponse
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return nil, fmt.Errorf("parse DynamoDB subclient modify response: %w", err)
	}
	return &resp, nil
}

// CvDeleteDynamoDBSubclient deletes a DynamoDB subclient by ID.
// API: (DELETE) /Subclient/{subclientId}
func CvDeleteDynamoDBSubclient(subclientId string) (*MsgDeleteDynamoDBSubclientResponse, error) {
	apiURL := os.Getenv("CV_CSIP") + "/Subclient/" + subclientId
	token := os.Getenv("AuthToken")
	respBody, err := makeHttpRequestErr(apiURL, http.MethodDelete, JSON, nil, JSON, token, 0)
	if err != nil {
		return nil, err
	}
	var resp MsgDeleteDynamoDBSubclientResponse
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return nil, fmt.Errorf("parse DynamoDB subclient delete response: %w", err)
	}
	return &resp, nil
}
