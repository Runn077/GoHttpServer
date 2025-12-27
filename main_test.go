package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleRoute(t *testing.T) {
	w := httptest.NewRecorder()

	handleRoute(w, nil)

	desiredCode := http.StatusOK
	if w.Code != desiredCode {
		t.Errorf("bad response code, expected %v but got %v\nbody: %s", desiredCode, w.Code, w.Body.String())
	}

	expectedMessage := []byte("Welcome to the Homepage\n")
	if !bytes.Equal(expectedMessage, w.Body.Bytes()) {
		t.Errorf("bad return, go %q expected %q", w.Body.Bytes(), expectedMessage)
	}
} 

func TestHandleGoodBye(t *testing.T) {
	w := httptest.NewRecorder()

	handleGoodBye(w, nil)

	desiredCode := http.StatusOK
	if w.Code != desiredCode {
		t.Errorf("bad response code, expected %v but got %v\nbody: %s", desiredCode, w.Code, w.Body.String())
	}

	expectedMessage := []byte("Goodbye\n")
	if !bytes.Equal(expectedMessage, w.Body.Bytes()) {
		t.Errorf("bad return, go %q expected %q", w.Body.Bytes(), expectedMessage)
	}  
}

func TestHandleHelloParameterized(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/hello?user=TestMan", nil)

	w := httptest.NewRecorder()

	handleHelloParameterized(w, req)

	desiredCode := http.StatusOK
	if w.Code != desiredCode {
		t.Errorf("Bad response code, expected %v but got %v\n", desiredCode, w.Code)
	}

	expectedMessage := []byte("Hello, TestMan\n")
	if !bytes.Equal(expectedMessage, w.Body.Bytes()) {
		t.Errorf("bad return, got %q expected %q", w.Body.Bytes(), expectedMessage)
	}
}

func TestHandleHelloParameterizedNoParam(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/hello/", nil)

	w := httptest.NewRecorder()

	handleHelloParameterized(w, req)

	desiredCode := http.StatusOK
	if w.Code != desiredCode {
		t.Errorf("Bad response code, expected %v but got %v\n", desiredCode, w.Code)
	}

	expectedMessage := []byte("Hello, User\n")
	if !bytes.Equal(expectedMessage, w.Body.Bytes()) {
		t.Errorf("bad return, got %q expected %q", w.Body.Bytes(), expectedMessage)
	}
}

func TestHandleHelloParameterizedWrongParam(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/hello?foo=bar", nil)

	w := httptest.NewRecorder()

	handleHelloParameterized(w, req)

	desiredCode := http.StatusOK
	if w.Code != desiredCode {
		t.Errorf("Bad response code, expected %v but got %v\n", desiredCode, w.Code)
	}

	expectedMessage := []byte("Hello, User\n")
	if !bytes.Equal(expectedMessage, w.Body.Bytes()) {
		t.Errorf("bad return, got %q expected %q", w.Body.Bytes(), expectedMessage)
	}
}

func TestHandleUserResponsesHello(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/responses/TestMan/hello", nil)
	req.SetPathValue("user", "TestMan")

	w := httptest.NewRecorder()

	handleUserResponsesHello(w, req)

	desiredCode := http.StatusOK
	if w.Code != desiredCode {
		t.Errorf("Bad response code, expected %v but got %v\n", desiredCode, w.Code)
	}

	expectedMessage := []byte("Hello, TestMan\n")
	if !bytes.Equal(expectedMessage, w.Body.Bytes()) {
		t.Errorf("bad return, got %q expected %q", w.Body.Bytes(), expectedMessage)
	}
}

func TestHandleHelloHeader(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/user/hello", nil)
	req.Header.Set("user", "Test Man")

	w := httptest.NewRecorder()

	handleHelloHeader(w, req)

	desiredCode := http.StatusOK
	if w.Code != desiredCode {
		t.Errorf("Bad response code, expected %v but got %v\n", desiredCode, w.Code)
	}

	expectedMessage := []byte("Hello, Test Man\n")
	if !bytes.Equal(expectedMessage, w.Body.Bytes()) {
		t.Errorf("bad return, got %q expected %q", w.Body.Bytes(), expectedMessage)
	}
}

func TestHandleHelloHeaderNoHeader(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/user/hello", nil)

	w := httptest.NewRecorder()

	handleHelloHeader(w, req)

	desiredCode := http.StatusBadRequest
	if w.Code != desiredCode {
		t.Errorf("Bad response code, expected %v but got %v\n", desiredCode, w.Code)
	}

	expectedMessage := []byte("invalid username provided\n")
	if !bytes.Equal(expectedMessage, w.Body.Bytes()) {
		t.Errorf("bad return, got %q expected %q", w.Body.Bytes(), expectedMessage)
	}
}

func TestHandleJSON(t *testing.T) {
	testRequest := UserData{
		Name: "Test Man",
	}

	marshalledRequestBody, err := json.Marshal(testRequest)
	if err != nil {
		t.Fatalf("error marshalling test request body: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/json", bytes.NewBuffer(marshalledRequestBody))

	w := httptest.NewRecorder()

	handleJSON(w, req)

	desiredCode := http.StatusOK
	if w.Code != desiredCode {
		t.Errorf("Bad response code, expected %v but got %v\n", desiredCode, w.Code)
	}

	expectedMessage := []byte("Hello, Test Man\n")
	if !bytes.Equal(expectedMessage, w.Body.Bytes()) {
		t.Errorf("bad return, got %q expected %q", w.Body.Bytes(), expectedMessage)
	}
}

func TestHandleJSONEmptyBody(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/json", nil)

	w := httptest.NewRecorder()

	handleJSON(w, req)

	desiredCode := http.StatusBadRequest
	if w.Code != desiredCode {
		t.Errorf("Bad response code, expected %v but got %v\n", desiredCode, w.Code)
	}

	expectedMessage := []byte("bad request body\n")
	if !bytes.Equal(expectedMessage, w.Body.Bytes()) {
		t.Errorf("bad return, got %q expected %q", w.Body.Bytes(), expectedMessage)
	}
}

func TestHandleJSONEmptyNameField(t *testing.T) {
	testRequest := UserData{
		Name: "",
	}

	marshalledRequestBody, err := json.Marshal(testRequest)
	if err != nil {
		t.Fatalf("error marshalling test request body: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/json", bytes.NewBuffer(marshalledRequestBody))

	w := httptest.NewRecorder()

	handleJSON(w, req)

	desiredCode := http.StatusBadRequest
	if w.Code != desiredCode {
		t.Errorf("Bad response code, expected %v but got %v\n", desiredCode, w.Code)
	}

	expectedMessage := []byte("invalid username provided\n")
	if !bytes.Equal(expectedMessage, w.Body.Bytes()) {
		t.Errorf("bad return, got %q expected %q", w.Body.Bytes(), expectedMessage)
	}
}