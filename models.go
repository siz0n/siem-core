package main

import (
	"encoding/json"
	"time"
)

type DBRequest struct { // запрос к бд
	Database string `json:"database"`
	Operation string `json:"operation"`
	Data json.RawMessage `json:"data,omitempty"`
	Query json.RawMessage `json:"query,omitempty"`
}

type DBResponse struct { // ответ бд
	Status string `json:"status"`
	Message string `json:"message"`
	Count int `json:"count"`
	Data  json.RawMessage `json:"data"`
}

type Event struct { // данные с бд
	ID string `json:"_id"`
	AgentID string `json:"agent_id"`
	Timestamp string `json:"timestamp"`
	Hostname string `json:"hostname"`
	Source string `json:"source"`
	EventType string `json:"event_type"`
	Severity string `json:"severity"`
	RawLog string `json:"raw_log"`
	User string `json:"user"`
	Process string `json:"process"`
	Command string `json:"command"`
}


func (e Event) ParsedTimeUTC() time.Time { // парсим время
	t, err := time.Parse(time.RFC3339Nano, e.Timestamp)
	if err != nil {
		t2, err2 := time.Parse(time.RFC3339, e.Timestamp)
		if err2 == nil {
			return t2.UTC()
		}
		return time.Time{}
	}
	return t.UTC()
}
