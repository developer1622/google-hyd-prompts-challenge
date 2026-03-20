// Package models defines all shared data structures for the EIE application.
// These structs are used across the API handler, Gemini client, and orchestrator.
package models

import "time"

// TriageRequest is the incoming multimodal data from the React frontend.
// It carries text description, GPS location, and optional file references.
type TriageRequest struct {
	Text      string  `json:"text"`       // Frantic text typed by the user or bystander
	Latitude  float64 `json:"latitude"`   // GPS latitude from the browser
	Longitude float64 `json:"longitude"`  // GPS longitude from the browser
	SessionID string  `json:"session_id"` // Unique session for WebSocket push-back
}

// GeminiAnalysis is the structured JSON that Gemini 1.5 Pro must return.
// We enforce this schema via Gemini's response_schema feature.
type GeminiAnalysis struct {
	Condition     string   `json:"condition"`      // e.g. "Cardiac Arrest", "Stroke"
	SeverityScore int      `json:"severity_score"` // 1 (minor) to 10 (life-threatening)
	Symptoms      []string `json:"symptoms"`       // List of observed symptoms
	EstimatedAge  string   `json:"estimated_age"`  // e.g. "40-50 years"
	Dos           []string `json:"dos"`            // Immediate actions the bystander should do
	Donts         []string `json:"donts"`          // Things the bystander must NOT do
	Summary       string   `json:"summary"`        // One-line summary for ambulance dispatch
}

// Hospital represents a nearby medical facility from the mock registry.
type Hospital struct {
	ID           int     `json:"id" db:"id"`
	Name         string  `json:"name" db:"name"`
	Address      string  `json:"address" db:"address"`
	Phone        string  `json:"phone" db:"phone"`
	Latitude     float64 `json:"latitude" db:"latitude"`
	Longitude    float64 `json:"longitude" db:"longitude"`
	DistanceKm   float64 `json:"distance_km"`    // Calculated on the fly
	Specialities string  `json:"specialities" db:"specialities"`
}

// Incident is the log entry saved to PostgreSQL after every triage event.
type Incident struct {
	ID           int            `json:"id" db:"id"`
	SessionID    string         `json:"session_id" db:"session_id"`
	InputText    string         `json:"input_text" db:"input_text"`
	Latitude     float64        `json:"latitude" db:"latitude"`
	Longitude    float64        `json:"longitude" db:"longitude"`
	Analysis     GeminiAnalysis `json:"analysis"`
	NearestHosp  string         `json:"nearest_hospital" db:"nearest_hospital"`
	DispatchedAt time.Time      `json:"dispatched_at" db:"dispatched_at"`
	CreatedAt    time.Time      `json:"created_at" db:"created_at"`
}

// WSMessage is the payload pushed to the React frontend over WebSocket.
type WSMessage struct {
	Type    string      `json:"type"`    // e.g. "ANALYSIS", "DISPATCH", "ERROR"
	Payload interface{} `json:"payload"` // Flexible payload per message type
}

// DispatchSummary is what we send to the simulated ambulance dispatcher API.
type DispatchSummary struct {
	SessionID  string         `json:"session_id"`
	Patient    GeminiAnalysis `json:"patient"`
	Hospital   Hospital       `json:"hospital"`
	RequestedAt time.Time     `json:"requested_at"`
}

// TriageResponse is the final HTTP response returned to the frontend (for non-WS clients).
type TriageResponse struct {
	SessionID string         `json:"session_id"`
	Analysis  GeminiAnalysis `json:"analysis"`
	Hospitals []Hospital     `json:"hospitals"`
	Message   string         `json:"message"`
}
