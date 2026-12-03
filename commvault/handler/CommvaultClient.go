package handler

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

var XML = "application/xml"
var JSON = "application/json"

func normalizeAuthToken(authToken string) string {
	token := strings.TrimSpace(authToken)
	if strings.HasPrefix(strings.ToLower(token), "bearer ") {
		token = strings.TrimSpace(token[len("Bearer "):])
	}
	return token
}

func setAuthHeaders(req *http.Request, authToken string) {
	token := normalizeAuthToken(authToken)
	if token == "" {
		return
	}

	// Legacy login tokens begin with QSDK and must be sent via AuthToken.
	if strings.HasPrefix(strings.ToUpper(token), "QSDK ") {
		req.Header.Set("AuthToken", token)
		return
	}

	// Access tokens created via /V4/AccessToken are bearer tokens.
	req.Header.Set("Authorization", "Bearer "+token)
}

func buildHttpReq(url string, method string, accept string, requestBody []byte, contentType string, authToken string, companyID int) (*http.Request, error) {
	if !strings.HasSuffix(url, "login") {
		LogEntry("REQUEST: ", "("+method+") "+url+"\nBODY: "+string(requestBody))
	}
	req, err := http.NewRequest(method, url, bytes.NewBuffer(requestBody))
	if err != nil {
		return req, err
	}
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Accept", accept)
	setAuthHeaders(req, authToken)
	if method == "POST" {
		req.Header.Set("operatorCompanyId", strconv.Itoa(companyID))
	}
	return req, err
}

func executeHttpReq(req *http.Request) ([]byte, error) {
	client := &http.Client{Timeout: time.Second * 1000}
	if os.Getenv("IGNORE_CERT") == "true" {
		config := &tls.Config{InsecureSkipVerify: true}
		transport := &http.Transport{TLSClientConfig: config}
		client.Transport = transport
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		dst := &bytes.Buffer{}
		json.Compact(dst, data)
		return nil, fmt.Errorf("status: %d, body: %s", resp.StatusCode, dst)
	}
	if !strings.HasSuffix(req.URL.String(), "login") {
		LogEntry("RESPONSE: ", string(data))
	}
	return data, nil
}

func execHttpRequestErr(url string, method string, accept string, requestBody []byte, contentType string, authToken string, companyID int) ([]byte, error) {
	req, err := buildHttpReq(url, method, accept, requestBody, contentType, authToken, companyID)
	if err != nil {
		return nil, err
	}
	return executeHttpReq(req)
}

func makeHttpRequestErr(url string, method string, accept string, requestBody []byte, contentType string, authToken string, companyID int) ([]byte, error) {
	data, err := execHttpRequestErr(url, method, accept, requestBody, contentType, authToken, companyID)
	if err != nil && strings.Contains(err.Error(), "status: 401") {
		if renewErr := RenewAccessToken(authToken); renewErr == nil {
			return execHttpRequestErr(url, method, accept, requestBody, contentType, os.Getenv("AuthToken"), companyID)
		}
	}
	return data, err
}

// makeHttpRequestBody always returns the response body, even on non-200 status codes.
// Use this for APIs (like /GetId) that embed useful data inside 404/409 responses.
func makeHttpRequestBody(url string, method string, accept string, requestBody []byte, contentType string, authToken string, companyID int) ([]byte, int, error) {
	req, err := buildHttpReq(url, method, accept, requestBody, contentType, authToken, companyID)
	if err != nil {
		return nil, 0, err
	}
	client := &http.Client{Timeout: time.Second * 1000}
	if os.Getenv("IGNORE_CERT") == "true" {
		config := &tls.Config{InsecureSkipVerify: true}
		transport := &http.Transport{TLSClientConfig: config}
		client.Transport = transport
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	data, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, err
	}
	if resp.StatusCode == 401 {
		if renewErr := RenewAccessToken(authToken); renewErr == nil {
			retryReq, retryReqErr := buildHttpReq(url, method, accept, requestBody, contentType, os.Getenv("AuthToken"), companyID)
			if retryReqErr != nil {
				return nil, 0, retryReqErr
			}
			retryResp, retryErr := client.Do(retryReq)
			if retryErr != nil {
				return nil, 0, retryErr
			}
			defer retryResp.Body.Close()
			retryData, retryReadErr := ioutil.ReadAll(retryResp.Body)
			if retryReadErr != nil {
				return nil, retryResp.StatusCode, retryReadErr
			}
			LogEntry("RESPONSE: ", string(retryData))
			return retryData, retryResp.StatusCode, nil
		}
	}
	LogEntry("RESPONSE: ", string(data))
	return data, resp.StatusCode, nil
}

func makeHttpRequest(url string, method string, accept string, requestBody []byte, contentType string, authToken string, companyID int) []byte {
	req, err := http.NewRequest(method, url, bytes.NewBuffer(requestBody))
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Accept", accept)
	setAuthHeaders(req, authToken)
	if method == "POST" {
		req.Header.Set("operatorCompanyId", strconv.Itoa(companyID))
	}
	if err != nil {
		panic(err)
	}
	client := &http.Client{Timeout: time.Second * 1000}
	if os.Getenv("IGNORE_CERT") == "true" {
		config := &tls.Config{InsecureSkipVerify: true}
		transport := &http.Transport{TLSClientConfig: config}
		client.Transport = transport
	}
	resp, err := client.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	data, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		panic(err)
	}
	if resp.StatusCode == 401 {
		if renewErr := RenewAccessToken(authToken); renewErr == nil {
			retryReq, retryReqErr := http.NewRequest(method, url, bytes.NewBuffer(requestBody))
			if retryReqErr != nil {
				panic(retryReqErr)
			}
			retryReq.Header.Set("Content-Type", contentType)
			retryReq.Header.Set("Accept", accept)
			setAuthHeaders(retryReq, os.Getenv("AuthToken"))
			if method == "POST" {
				retryReq.Header.Set("operatorCompanyId", strconv.Itoa(companyID))
			}
			retryResp, retryErr := client.Do(retryReq)
			if retryErr != nil {
				panic(retryErr)
			}
			defer retryResp.Body.Close()
			retryData, retryReadErr := ioutil.ReadAll(retryResp.Body)
			if retryReadErr != nil {
				panic(retryReadErr)
			}
			return retryData
		}
	}
	return data
}

func ToStringArray(itemsRaw []interface{}) []string {
	if itemsRaw != nil {
		items := make([]string, len(itemsRaw))
		for i, raw := range itemsRaw {
			items[i] = raw.(string)
		}
		return items
	} else {
		return nil
	}
}

func ToIntArray(itemsRaw []interface{}) []int {
	if itemsRaw != nil {
		items := make([]int, len(itemsRaw))
		for i, raw := range itemsRaw {
			items[i] = raw.(int)
		}
		return items
	} else {
		return nil
	}
}

func ToLongArray(itemsRaw []interface{}) []int64 {
	if itemsRaw != nil {
		items := make([]int64, len(itemsRaw))
		for i, raw := range itemsRaw {
			items[i] = raw.(int64)
		}
		return items
	} else {
		return nil
	}
}

func ToFloatArray(itemsRaw []interface{}) []float32 {
	if itemsRaw != nil {
		items := make([]float32, len(itemsRaw))
		for i, raw := range itemsRaw {
			items[i] = raw.(float32)
		}
		return items
	} else {
		return nil
	}
}

func ToDoubleArray(itemsRaw []interface{}) []float64 {
	if itemsRaw != nil {
		items := make([]float64, len(itemsRaw))
		for i, raw := range itemsRaw {
			items[i] = raw.(float64)
		}
		return items
	} else {
		return nil
	}
}

func ToBooleanArray(itemsRaw []interface{}) []bool {
	if itemsRaw != nil {
		items := make([]bool, len(itemsRaw))
		for i, raw := range itemsRaw {
			items[i] = raw.(bool)
		}
		return items
	} else {
		return nil
	}
}

func ToStringValue(val interface{}, omitempty bool) *string {
	tmp := val.(string)
	if omitempty && tmp == "" {
		return nil
	}
	return &tmp
}

func ToIntValue(val interface{}, omitempty bool) *int {
	tmp := val.(int)
	if omitempty && tmp == 0 {
		return nil
	}
	return &tmp
}

func ToLongValue(val interface{}, omitempty bool) *int64 {
	tmp := int64(val.(int))
	if omitempty && tmp == 0 {
		return nil
	}
	return &tmp
}

func ToFloatValue(val interface{}, omitempty bool) *float32 {
	tmp := val.(float32)
	if omitempty && tmp == 0 {
		return nil
	}
	return &tmp
}

func ToDoubleValue(val interface{}, omitempty bool) *float64 {
	tmp := val.(float64)
	if omitempty && tmp == 0 {
		return nil
	}
	return &tmp
}

// func ToBooleanValue(val interface{}, omitempty bool) *bool {
// 	tmp := val.(bool)
// 	return &tmp
// }

func ToBooleanValue(val interface{}, omitempty bool) *bool {
	switch v := val.(type) {
	case bool:
		if omitempty && !v {
			return nil
		}
		return &v
	case string:
		t := true
		f := false
		if strings.EqualFold(v, "true") {
			return &t
		}
		if strings.EqualFold(v, "false") {
			if omitempty {
				return nil
			}
			return &f
		}
	}
	return nil
}

func LogEntry(prefix string, entry string) {
	if os.Getenv("CV_LOGGING") == "true" {
		f, err := os.OpenFile("terraform.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			panic(err)
		}
		defer f.Close()

		logger := log.New(f, "", log.LstdFlags)
		logger.Println(prefix + ": " + entry)
	}
}
