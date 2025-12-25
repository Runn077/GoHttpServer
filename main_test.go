package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleHello(t *testing.T) {
	w := httptest.NewRecorder()

	handleHello(w, nil)

	desiredCode := http.StatusOK
	if w.Code != desiredCode {
		t.Errorf("bad response code, expected %v but got %v\nbody: %s", desiredCode, w.Code, w.Body.String())
	}

	expectedMessage := []byte("Hello World\n")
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
