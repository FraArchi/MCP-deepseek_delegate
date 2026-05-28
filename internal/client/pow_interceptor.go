package client

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	
	"deepseek-pp-cli/internal/config"
	"deepseek-pp-cli/internal/pow"
)

// PowResponse matches the expected x-ds-pow-response header format
type PowResponse struct {
	Algorithm  string `json:"algorithm"`
	Challenge  string `json:"challenge"`
	Salt       string `json:"salt"`
	Answer     int64  `json:"answer"`
	Signature  string `json:"signature"`
	TargetPath string `json:"target_path"`
}

func solveChallengeAndInjectHeader(ctx context.Context, cfg *config.Config, req *http.Request) error {
	// 1. Fetch the challenge
	challengeReq, err := http.NewRequestWithContext(ctx, "POST", "https://chat.deepseek.com/api/v0/chat/create_pow_challenge", bytes.NewReader([]byte(fmt.Sprintf(`{"target_path":"%s"}`, req.URL.Path))))
	if err != nil {
		return err
	}
	
	// Apply common headers for the challenge request too
	setBaseHeaders(challengeReq)
	
	if cfg.DeepseekUserToken != "" {
		challengeReq.Header.Set("Authorization", "Bearer "+cfg.DeepseekUserToken)
	}

	client := &http.Client{}
	resp, err := client.Do(challengeReq)
	if err != nil {
		return fmt.Errorf("failed to fetch pow challenge: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to get pow challenge: status %d", resp.StatusCode)
	}

	var powResp struct {
		Data struct {
			BizData struct {
				Challenge pow.Challenge `json:"challenge"`
			} `json:"biz_data"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&powResp); err != nil {
		return fmt.Errorf("failed to parse pow challenge: %w", err)
	}
	
	ch := powResp.Data.BizData.Challenge
	
	// 2. Solve the challenge
	answer, err := pow.SolvePow(ctx, ch.Challenge, ch.Salt, ch.ExpireAt, ch.Difficulty)
	if err != nil {
		return fmt.Errorf("failed to solve PoW: %w", err)
	}

	// 3. Create the response header
	solution := PowResponse{
		Algorithm:  ch.Algorithm,
		Challenge:  ch.Challenge,
		Salt:       ch.Salt,
		Answer:     answer,
		Signature:  ch.Signature,
		TargetPath: ch.TargetPath,
	}
	
	solutionBytes, err := json.Marshal(solution)
	if err != nil {
		return err
	}
	
	// Set the required headers
	setBaseHeaders(req)
	req.Header.Set("x-ds-pow-response", base64.StdEncoding.EncodeToString(solutionBytes))
	
	return nil
}

func setBaseHeaders(req *http.Request) {
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("accept-charset", "UTF-8")
	req.Header.Set("User-Agent", "DeepSeek/2.0.4 Android/35")
	req.Header.Set("x-client-platform", "android")
	req.Header.Set("x-client-version", "2.0.4")
	req.Header.Set("x-client-locale", "zh_CN")
}
