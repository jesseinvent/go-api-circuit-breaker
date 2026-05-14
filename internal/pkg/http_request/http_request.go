package httprequest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

type Request struct {
	Url 	string
	Method 	HttpMethod
	Data 	map[string]any
	Header 	map[string]any
}

type HttpResponse struct {
	Status 	bool
	Data 	[]byte
	Latency int
}

type HttpErrorResponse struct {
	StatusCode string
	Message string
}

type HttpMethod string

const (
	GET HttpMethod = "GET"
	POST HttpMethod = "POST"
)

type HttpRequestService interface {
	MakeRequest(request *Request) (*HttpResponse, error) 
}

type httpRequestService struct {
	Client http.Client
}

func NewHttpRequest() HttpRequestService {
	return &httpRequestService{
		Client: http.Client{},
	}
}

// Initiate http request
func (s *httpRequestService) MakeRequest(request *Request) (*HttpResponse, error) {

	startTime := time.Now()

	jsonData, err := json.Marshal(request.Data)

	if err != nil {
		return nil, fmt.Errorf("could not parse json body - %v", err)
	}

	bodyBuffer := bytes.NewBuffer(jsonData)

	req, err := http.NewRequest(string(request.Method), request.Url, bodyBuffer)

	req.Header.Set("Content-Type", "application/json")

	// if request.Header != nil {
	// }

	resp, err := s.Client.Do(req)

	if err != nil {
		return nil, fmt.Errorf("request failed - %v", err)
	}

	defer resp.Body.Close()

	log.Printf("%s - %d", request.Url, resp.StatusCode)

	latency := time.Since(startTime).Milliseconds()

	log.Printf("%s request took - %d ms \n", request.Url, latency)

	var body []byte

	body, err = io.ReadAll(resp.Body)
	
	if err != nil {
		return nil, fmt.Errorf("http request failed, could not read request body - %v", err)
	}

	statusCode := resp.StatusCode

	if statusCode != http.StatusOK && statusCode != http.StatusCreated {

		if statusCode != http.StatusBadRequest && statusCode != http.StatusNotFound {
			return nil, fmt.Errorf("%d", statusCode)
		}

		return nil, fmt.Errorf("request failed with status %v, body - %v", resp.StatusCode, string(body))
	}

	return &HttpResponse{
		Status: true,
		Latency: int(latency),
		Data: body,
	}, nil 
}