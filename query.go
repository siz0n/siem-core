package main

import (
	"encoding/json"
	"strings"
	"time"
)

type EventsQueryParams struct {
	Page int
	PageSize int
	Sort string // "-timestamp" or "timestamp"

	FromTS string
	ToTS string

	AgentID string
	Hostname string
	Source string
	EventType string
	Severity string
	User string
	Process string
	Command string

	Q string // text search
}

func BuildMiniDBMSQuery(p EventsQueryParams) json.RawMessage {
	conds := make([]any, 0, 8) // список условий

	eq := func(field, val string) {
		if strings.TrimSpace(val) == "" {
			return
		}
		conds = append(conds, map[string]any{
			field: map[string]any{"$eq": val},
		})
	}

	eq("agent_id", p.AgentID)
	eq("hostname", p.Hostname)
	eq("source", p.Source)
	eq("event_type", p.EventType)
	eq("severity", p.Severity)
	eq("user", p.User)
	eq("process", p.Process)
	eq("command", p.Command)

	// time window
	if strings.TrimSpace(p.FromTS) != "" {
		conds = append(conds, map[string]any{
			"timestamp": map[string]any{"$gt": p.FromTS}, // psole
		})
	}
	if strings.TrimSpace(p.ToTS) != "" {
		conds = append(conds, map[string]any{
			"timestamp": map[string]any{"$lt": p.ToTS}, // до
		})
	}

	// фильтр
	if q := strings.TrimSpace(p.Q); q != "" {
		pattern := "%" + q + "%"
		conds = append(conds, map[string]any{
			"raw_log": map[string]any{"$like": pattern},
		})
	}

	var root any // формирование запроса 
	if len(conds) == 0 {
		root = map[string]any{} // {}
	} else if len(conds) == 1 {
		root = conds[0]
	} else {
		root = map[string]any{"$and": conds}
	}

	b, _ := json.Marshal(root)
	return json.RawMessage(b)
}


func ISOFromNowMinusHours(hours int) string {
	t := time.Now().UTC().Add(-time.Duration(hours) * time.Hour)
	return t.Format(time.RFC3339Nano)
}
