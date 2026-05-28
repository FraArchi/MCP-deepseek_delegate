package cli

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"deepseek-pp-cli/internal/client"
	"deepseek-pp-cli/internal/cliutil"
	"deepseek-pp-cli/internal/config"
)

var globalSessionID string
var globalParentMsgID *int64
var globalLastUserPrompt string

func newProxyStartCmd(flags *rootFlags) *cobra.Command {
	var port int
	cmd := &cobra.Command{
		Use:   "start",
		Short: "Run a local OpenAI-compatible server backed by the DeepSeek Web API.",
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) { return nil }
			if cliutil.IsVerifyEnv() { return nil }

			cfg, err := config.Load(flags.configPath)
			if err != nil { return err }
			apiClient := client.New(cfg, 0, 0)
			
			// Start with an initial session
			session, err := createSession(apiClient)
			if err != nil {
				log.Printf("⚠️ WARNING: Failed to create initial session: %v", err)
			} else {
				globalSessionID = session
				log.Printf("✅ SUCCESS: Created initial Web Session ID: %s", globalSessionID)
			}

			http.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
				handleChatCompletion(w, r, apiClient)
			})
			
			http.HandleFunc("/v1/models", func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(map[string]any{
					"object": "list",
					"data": []map[string]any{
						{"id": "deepseek-v4-flash", "object": "model", "owned_by": "deepseek"},
						{"id": "deepseek-v4-flash-think", "object": "model", "owned_by": "deepseek"},
						{"id": "deepseek-v4-pro", "object": "model", "owned_by": "deepseek"},
						{"id": "deepseek-v4-pro-think", "object": "model", "owned_by": "deepseek"},
					},
				})
			})

			fmt.Fprintf(cmd.OutOrStdout(), "Starting Ultra-Safe Proxy on http://localhost:%d\n", port)
			return http.ListenAndServe(fmt.Sprintf(":%d", port), nil)
		},
	}
	cmd.Flags().IntVar(&port, "port", 8084, "Port to listen on")
	return cmd
}

type OAIMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type OAIRequest struct {
	Model    string       `json:"model"`
	Messages []OAIMessage `json:"messages"`
	Stream   bool         `json:"stream"`
}

func createSession(c *client.Client) (string, error) {
	resp, err := c.DoRaw("POST", "/api/v0/chat_session/create", map[string]any{"agent": "chat"})
	if err != nil { return "", err }
	defer resp.Body.Close()
	var data struct {
		Data struct {
			BizData struct {
				ID string `json:"id"`
			} `json:"biz_data"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil { return "", err }
	return data.Data.BizData.ID, nil
}

func handleChatCompletion(w http.ResponseWriter, r *http.Request, c *client.Client) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var oaiReq OAIRequest
	if err := json.NewDecoder(r.Body).Decode(&oaiReq); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	lastUserMsg := ""
	for i := len(oaiReq.Messages) - 1; i >= 0; i-- {
		if oaiReq.Messages[i].Role == "user" {
			lastUserMsg = oaiReq.Messages[i].Content
			break
		}
	}
	if lastUserMsg == "" && len(oaiReq.Messages) > 0 {
		lastUserMsg = oaiReq.Messages[len(oaiReq.Messages)-1].Content
	}

	// Fake response for background "Title Generation"
	if (strings.Contains(strings.ToLower(lastUserMsg), "title") || strings.Contains(strings.ToLower(lastUserMsg), "titolo")) && len(lastUserMsg) < 150 {
		log.Printf("Intercepted background title request. Returning fake response.")
		sendFakeResponseJSON(w, oaiReq, "DeepSeek Chat")
		return
	}

	// ANTI-SPAM DEBOUNCE: Only create a new session if it's a new chat AND not a retry of the same prompt
	if len(oaiReq.Messages) <= 2 && lastUserMsg != globalLastUserPrompt {
		log.Printf("Detected NEW conversation start. Creating fresh DeepSeek session.")
		session, err := createSession(c)
		if err == nil {
			globalSessionID = session
			globalParentMsgID = nil
		}
	}
	globalLastUserPrompt = lastUserMsg

	modelType := "expert"
	if strings.Contains(oaiReq.Model, "flash") {
		modelType = "default"
	}
	thinkingEnabled := strings.Contains(oaiReq.Model, "think")

	payload := map[string]any{
		"chat_session_id":  globalSessionID,
		"prompt":           lastUserMsg,
		"model_type":       modelType,
		"thinking_enabled": thinkingEnabled,
		"search_enabled":   true,
		"ref_file_ids":     []string{},
	}
	
	if globalParentMsgID != nil {
		payload["parent_message_id"] = *globalParentMsgID
	} else {
		payload["parent_message_id"] = nil
	}

	log.Printf("Sending request to DeepSeek (Session: %s, Parent: %v)", globalSessionID, globalParentMsgID)

	resp, err := c.DoRaw("POST", "/api/v0/chat/completion", payload)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()
	
	bodyBytes, _ := io.ReadAll(resp.Body)
	resp.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

	if resp.StatusCode != http.StatusOK {
		log.Printf("❌ ERROR: HTTP %d: %s", resp.StatusCode, string(bodyBytes))
		w.WriteHeader(resp.StatusCode)
		io.Copy(w, resp.Body)
		return
	}

	// CHECK IF IT'S ACTUALLY SSE. If it's pure JSON, it's a biz error (e.g. rate limit, banned token)
	bodyStr := string(bodyBytes)
	if !strings.Contains(bodyStr, "data:") {
		log.Printf("⚠️ WARNING: DeepSeek returned pure JSON instead of stream. Possible biz_error: %s", bodyStr)
		http.Error(w, "DeepSeek returned business error instead of stream", http.StatusBadGateway)
		return
	}

	if oaiReq.Stream {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")
		
		var accumulatedResponse strings.Builder
		processSSEStream(resp.Body, func(content string, newParentID *int64) {
			if newParentID != nil {
				globalParentMsgID = newParentID
			}
			if content != "" {
				accumulatedResponse.WriteString(content)
				chunkBytes, _ := json.Marshal(map[string]any{
					"id":      "chatcmpl-123",
					"object":  "chat.completion.chunk",
					"created": time.Now().Unix(),
					"model":   oaiReq.Model,
					"choices": []map[string]any{{ "index": 0, "delta": map[string]any{"content": content} }},
				})
				fmt.Fprintf(w, "data: %s\n\n", string(chunkBytes))
				w.(http.Flusher).Flush()
			}
		})
		fmt.Fprint(w, "data: [DONE]\n\n")
		w.(http.Flusher).Flush()
		log.Printf("Stream finished. Length: %d", accumulatedResponse.Len())
		
	} else {
		w.Header().Set("Content-Type", "application/json")
		var accumulatedResponse strings.Builder
		processSSEStream(resp.Body, func(content string, newParentID *int64) {
			if newParentID != nil {
				globalParentMsgID = newParentID
			}
			accumulatedResponse.WriteString(content)
		})
		
		json.NewEncoder(w).Encode(map[string]any{
			"id":      "chatcmpl-123",
			"object":  "chat.completion",
			"created": time.Now().Unix(),
			"model":   oaiReq.Model,
			"choices": []map[string]any{{
				"index": 0,
				"message": map[string]any{"role": "assistant", "content": accumulatedResponse.String()},
				"finish_reason": "stop",
			}},
		})
		log.Printf("Non-stream finished. Length: %d", accumulatedResponse.Len())
	}
}

func processSSEStream(body io.Reader, onChunk func(content string, newParentID *int64)) {
	reader := bufio.NewReader(body)
	currentFragType := ""
	
	for {
		line, err := reader.ReadString('\n')
		if err != nil { break }
		line = strings.TrimSpace(line)
		
		if !strings.HasPrefix(line, "data: ") { continue }
		dataStr := strings.TrimPrefix(line, "data: ")
		
		var dsData map[string]any
		if err := json.Unmarshal([]byte(dataStr), &dsData); err != nil { continue }

		if vObj, ok := dsData["v"].(map[string]any); ok {
			if respObj, ok := vObj["response"].(map[string]any); ok {
				if mID, ok := respObj["message_id"].(float64); ok {
					id := int64(mID)
					onChunk("", &id)
				}
			}
		}

		contentToSend := ""
		p, hasP := dsData["p"].(string)

		if hasP {
			if p == "response/fragments" {
				if vArr, ok := dsData["v"].([]any); ok && len(vArr) > 0 {
					if lastFrag, ok := vArr[len(vArr)-1].(map[string]any); ok {
						if typ, ok := lastFrag["type"].(string); ok {
							currentFragType = typ
							if typ == "RESPONSE" {
								if cVal, ok := lastFrag["content"].(string); ok {
									contentToSend = cVal
								}
							}
						}
					}
				}
			} else if strings.Contains(p, "response/fragments") && strings.Contains(p, "content") {
				if currentFragType == "RESPONSE" {
					if v, ok := dsData["v"].(string); ok {
						contentToSend = v
					}
				}
			}
		} else {
			if currentFragType == "RESPONSE" {
				if v, ok := dsData["v"].(string); ok {
					contentToSend = v
				}
			}
		}

		if contentToSend != "" {
			onChunk(contentToSend, nil)
		}
	}
}

func sendFakeResponseJSON(w http.ResponseWriter, req OAIRequest, content string) {
	if req.Stream {
		w.Header().Set("Content-Type", "text/event-stream")
		chunkBytes, _ := json.Marshal(map[string]any{
			"id": "chatcmpl-fake", "object": "chat.completion.chunk", "created": time.Now().Unix(), "model": req.Model,
			"choices": []map[string]any{{ "index": 0, "delta": map[string]any{"content": content} }},
		})
		fmt.Fprintf(w, "data: %s\n\n", string(chunkBytes))
		fmt.Fprint(w, "data: [DONE]\n\n")
	} else {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"id": "chatcmpl-fake", "object": "chat.completion", "created": time.Now().Unix(), "model": req.Model,
			"choices": []map[string]any{{ "index": 0, "message": map[string]any{"role": "assistant", "content": content}, "finish_reason": "stop" }},
		})
	}
}
