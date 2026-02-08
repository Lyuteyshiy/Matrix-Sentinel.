package ai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

// Define structures outside to avoid inline nesting errors
type GeminiPart struct {
	Text string `json:"text"`
}

type GeminiContent struct {
	Parts []GeminiPart `json:"parts"`
}

type GeminiRequest struct {
	Contents []GeminiContent `json:"contents"`
}

func RequestFix(key, vuln, code string) (string, error) {
	url := "https://generativelanguage.googleapis.com/v1beta/models/gemini-1.5-flash:generateContent?key=" + key
	prompt := fmt.Sprintf("Fix Solidity vuln %s in: %s. Output ONLY code.", vuln, code)

	// Clean initialization of the request
	reqBody := GeminiRequest{
		Contents: []GeminiContent{
			{
				Parts: []GeminiPart{
					{Text: prompt},
				},
			},
		},
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	// Use a proper map for decoding or a response struct
	var res map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return "", err
	}

	return fmt.Sprintf("%v", res), nil
}
