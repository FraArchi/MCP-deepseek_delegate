package apiaggregator

import (
	"bufio"
	"encoding/json"
	"io"
	"strings"
)

type AggregatedResponse struct {
	Content   string `json:"content"`
	MessageID int64  `json:"message_id"`
}

func AggregateSSE(body io.Reader) (string, error) {
	reader := bufio.NewReader(body)
	var fullContent strings.Builder
	var lastMessageID int64
	currentFragType := ""

	for {
		line, err := reader.ReadString('\n')
		if err == io.EOF { break }
		if err != nil { return "", err }
		line = strings.TrimSpace(line)

		if !strings.HasPrefix(line, "data: ") { continue }
		dataStr := strings.TrimPrefix(line, "data: ")

		var dsData map[string]any
		if err := json.Unmarshal([]byte(dataStr), &dsData); err != nil { continue }

		// Estrai Message ID per la cronologia
		if vObj, ok := dsData["v"].(map[string]any); ok {
			if respObj, ok := vObj["response"].(map[string]any); ok {
				if mID, ok := respObj["message_id"].(float64); ok {
					lastMessageID = int64(mID)
				}
			}
		}

		// Estrai Contenuto
		p, hasP := dsData["p"].(string)
		if hasP && p == "response/fragments" {
			if vArr, ok := dsData["v"].([]any); ok && len(vArr) > 0 {
				if lastFrag, ok := vArr[len(vArr)-1].(map[string]any); ok {
					if typ, ok := lastFrag["type"].(string); ok {
						currentFragType = typ
						if typ == "RESPONSE" {
							if cVal, ok := lastFrag["content"].(string); ok {
								fullContent.WriteString(cVal)
							}
						}
					}
				}
			}
		} else if strings.Contains(p, "content") && currentFragType == "RESPONSE" {
			if v, ok := dsData["v"].(string); ok {
				fullContent.WriteString(v)
			}
		}
	}

	res := AggregatedResponse{
		Content:   fullContent.String(),
		MessageID: lastMessageID,
	}
	out, _ := json.Marshal(res)
	return string(out), nil
}
