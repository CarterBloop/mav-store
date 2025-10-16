package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/http/httptest"
)

func RunSelfTest(r http.Handler, verbose bool) error {
	vlog := func(format string, args ...any) {
		if verbose {
			log.Printf(format, args...)
		}
	}

	vlog("---- Starting API Self-Test ----")

	doReq := func(method, path string, body any) (*httptest.ResponseRecorder, error) {
		var buf bytes.Buffer
		if body != nil {
			_ = json.NewEncoder(&buf).Encode(body)
		}
		req := httptest.NewRequest(method, path, &buf)
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w, nil
	}

	expect := func(step, method, path string, got, want int, body []byte) error {
		if got != want {
			return errors.New(
				step + " failed: " + method + " " + path +
					" -> expected " + http.StatusText(want) +
					", got " + http.StatusText(got) +
					" (" + string(body) + ")",
			)
		}
		return nil
	}

	// 1. Create vehicle
	w, _ := doReq("POST", "/vehicles", map[string]any{
		"name":     "TestVehicle",
		"model":    "Quadcopter",
		"firmware": "ArduCopter 4.5.2",
	})
	vlog("POST /vehicles -> %d", w.Code)
	if err := expect("CreateVehicle", "POST", "/vehicles", w.Code, http.StatusOK, w.Body.Bytes()); err != nil {
		return err
	}

	var vehicle map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &vehicle); err != nil {
		return err
	}
	vehicleID := vehicle["id"].(string)

	// 2. Get vehicle
	w, _ = doReq("GET", "/vehicles/"+vehicleID, nil)
	vlog("GET /vehicles/{id} -> %d", w.Code)
	if err := expect("GetVehicle", "GET", "/vehicles/"+vehicleID, w.Code, http.StatusOK, w.Body.Bytes()); err != nil {
		return err
	}

	// 3. Update vehicle
	w, _ = doReq("PUT", "/vehicles/"+vehicleID, map[string]any{
		"name":     "UpdatedVehicle",
		"model":    "Hexacopter",
		"firmware": "ArduPilot 5.0.0",
	})
	vlog("PUT /vehicles/{id} -> %d", w.Code)
	if err := expect("UpdateVehicle", "PUT", "/vehicles/"+vehicleID, w.Code, http.StatusNoContent, w.Body.Bytes()); err != nil {
		return err
	}

	// 4. Create session
	w, _ = doReq("POST", "/vehicles/"+vehicleID+"/sessions", map[string]any{
		"source": "test-source.tlog",
	})
	vlog("POST /vehicles/{id}/sessions -> %d", w.Code)
	if err := expect("CreateSession", "POST", "/vehicles/"+vehicleID+"/sessions", w.Code, http.StatusOK, w.Body.Bytes()); err != nil {
		return err
	}

	var session map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &session); err != nil {
		return err
	}
	sessionID := session["id"].(string)

	// 6. Get telemetry
	w, _ = doReq("GET", "/sessions/"+sessionID+"/telemetry", nil)
	vlog("GET /sessions/{id}/telemetry -> %d", w.Code)
	if err := expect("GetTelemetry", "GET", "/sessions/"+sessionID+"/telemetry", w.Code, http.StatusOK, w.Body.Bytes()); err != nil {
		return err
	}

	// 7. Delete session
	w, _ = doReq("DELETE", "/sessions/"+sessionID, nil)
	vlog("DELETE /sessions/{id} -> %d", w.Code)
	if err := expect("DeleteSession", "DELETE", "/sessions/"+sessionID, w.Code, http.StatusNoContent, w.Body.Bytes()); err != nil {
		return err
	}

	// 8. Delete vehicle
	w, _ = doReq("DELETE", "/vehicles/"+vehicleID, nil)
	vlog("DELETE /vehicles/{id} -> %d", w.Code)
	if err := expect("DeleteVehicle", "DELETE", "/vehicles/"+vehicleID, w.Code, http.StatusNoContent, w.Body.Bytes()); err != nil {
		return err
	}

	vlog("---- Self-Test Completed Successfully ----")
	return nil
}
