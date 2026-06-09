package httprequest

import (
	"bytes"
	"encoding/json"
	"errors"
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
	StatusCode int
	Message string
}

type HttpMethod string

const (
	GET HttpMethod = "GET"
	POST HttpMethod = "POST"
)

type HttpRequestService interface {
	MakeRequest(request *Request) (*HttpResponse, *HttpErrorResponse, error) 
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
func (s *httpRequestService) MakeRequest(request *Request) (*HttpResponse, *HttpErrorResponse, error) {

	startTime := time.Now()

	jsonData, err := json.Marshal(request.Data)

	if err != nil {
		return nil, nil, errors.New("error parsing json")
	}

	bodyBuffer := bytes.NewBuffer(jsonData)

	req, err := http.NewRequest(string(request.Method), request.Url, bodyBuffer)

	if err != nil {
		return nil, nil, fmt.Errorf("error creating http request - %v", err)
	}

	req.Header.Set("Content-Type", "application/json")

	// if request.Header != nil {
	// }

	resp, err := s.Client.Do(req)

	if err != nil {
		return nil, nil, fmt.Errorf("request failed - %v", err)
	}

	defer func() {
		if err := resp.Body.Close(); err != nil {
			log.Printf("error closing response body - %v", err)
		}
	}()

	log.Printf("%s - %d", request.Url, resp.StatusCode)

	latency := time.Since(startTime).Milliseconds()

	log.Printf("%s request took - %d ms \n", request.Url, latency)

	var body []byte

	body, err = io.ReadAll(resp.Body)
	
	if err != nil {
		return nil, nil, fmt.Errorf("http request failed, could not read request body - %v", err)
	}

	statusCode := resp.StatusCode

	if statusCode != http.StatusOK && statusCode != http.StatusCreated {

		if statusCode != http.StatusBadRequest && statusCode != http.StatusNotFound {
			return nil, &HttpErrorResponse{
							StatusCode: statusCode,	
							Message: fmt.Sprintf("request failed with status %v, body - %v", resp.StatusCode, string(body)),
				 	}, nil
		}
	}

	return &HttpResponse{
		Status: true,
		Latency: int(latency),
		Data: body,
	}, nil, nil 
}