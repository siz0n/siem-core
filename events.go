package main

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

func RegisterEventsRoutes(r *gin.RouterGroup, db *DBClient) {
	r.GET("/events", func(c *gin.Context) { eventsList(c, db) })
	r.GET("/events/:id", func(c *gin.Context) { eventsGetOne(c, db) })
	r.GET("/events/export", func(c *gin.Context) { eventsExport(c, db) })
}

type eventsQuery struct {
	WindowHours int
	Page int
	PageSize int

	Q string // поиск
	Severity string
	Source string
}

func parseEventsQuery(c *gin.Context) eventsQuery {
	wh, _ := strconv.Atoi(c.DefaultQuery("window_hours", "24"))
	if wh < 1 {
		wh = 24
	}
	if wh > 168 {
		wh = 168
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	if page < 1 {
		page = 1
	}

	ps, _ := strconv.Atoi(c.DefaultQuery("page_size", "50"))
	if ps < 1 {
		ps = 50
	}
	if ps > 500 {
		ps = 500
	}

	q := strings.TrimSpace(c.Query("q"))
	sev := strings.TrimSpace(c.Query("severity"))
	src := strings.TrimSpace(c.Query("source"))

	return eventsQuery{
		WindowHours: wh,
		Page: page,
		PageSize: ps,
		Q: q,
		Severity: sev,
		Source: src,
	}
}

func filterEvents(items []Event, q eventsQuery) []Event {
	out := make([]Event, 0, len(items)) // делаем срез

	for _, e := range items {
		if q.Severity != "" && !strings.EqualFold(e.Severity, q.Severity) { // фильтр без регистра
			continue
		}
		if q.Source != "" && e.Source != q.Source {
			continue
		}

		if q.Q != "" { // search
			all := strings.ToLower(strings.Join([]string{
				e.RawLog,
				e.EventType,
				e.User,
				e.Process,
				e.Hostname,
				e.Source,
				e.AgentID,
				e.Command,
			}, " "))

			if !strings.Contains(all, strings.ToLower(q.Q)) {
				continue
			}
		}

		out = append(out, e)
	}


	sort.Slice(out, func(i, j int) bool { // сортировка
		if out[i].Timestamp != out[j].Timestamp {
			return out[i].Timestamp > out[j].Timestamp
		}
		return out[i].ID > out[j].ID
	})

	return out
}

func eventsList(c *gin.Context, db *DBClient) {
	q := parseEventsQuery(c) // читаем параметры

	// Берём события из MiniDBMS только за окно времени
	query := map[string]any{
		"timestamp": map[string]any{"$gt": ISOFromNowMinusHours(q.WindowHours)},
	}
	b, _ := json.Marshal(query)

	resp, err := db.Find(b) // вызов бд
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	if resp.Status != "success" {
		c.JSON(http.StatusBadGateway, gin.H{"error": "db status: " + resp.Status})
		return
	}

	var items []Event // парсинг массива событий
	_ = json.Unmarshal(resp.Data, &items)

	filtered := filterEvents(items, q)
	total := len(filtered)

	start := (q.Page - 1) * q.PageSize // страницы
	if start > total {
		start = total
	}
	end := start + q.PageSize
	if end > total {
		end = total
	}

	pageItems := filtered[start:end]

	c.JSON(http.StatusOK, gin.H{ // ответ клиенту
		"page": q.Page,
		"page_size": q.PageSize,
		"total": total,
		"items": pageItems,
	})
}

func eventsGetOne(c *gin.Context, db *DBClient) { // получить событие по ид
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing id"})
		return
	}

	// Ищем по _id (MiniDBMS умеет eq)
	query := map[string]any{"_id": id}
	b, _ := json.Marshal(query)

	resp, err := db.Find(b)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	if resp.Status != "success" {
		c.JSON(http.StatusBadGateway, gin.H{"error": "db status: " + resp.Status})
		return
	}

	var items []Event
	_ = json.Unmarshal(resp.Data, &items)
	if len(items) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"item": items[0]})
}

func eventsExport(c *gin.Context, db *DBClient) {
	q := parseEventsQuery(c)
	format := strings.ToLower(strings.TrimSpace(c.DefaultQuery("format", "json")))
	if format != "json" && format != "csv" { // читаем формат
		c.JSON(http.StatusBadRequest, gin.H{"error": "format must be json|csv"})
		return
	}

	// Load window from DB
	query := map[string]any{
		"timestamp": map[string]any{"$gt": ISOFromNowMinusHours(q.WindowHours)},
	}
	b, _ := json.Marshal(query)

	resp, err := db.Find(b)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	if resp.Status != "success" {
		c.JSON(http.StatusBadGateway, gin.H{"error": "db status: " + resp.Status})
		return
	}

	var items []Event
	_ = json.Unmarshal(resp.Data, &items)

	filtered := filterEvents(items, q)

	if format == "json" {
		c.Header("Content-Type", "application/json")
		c.Header("Content-Disposition", "attachment; filename=events.json")
		c.JSON(http.StatusOK, gin.H{
			"items":       filtered,
			"total":       len(filtered),
			"exported_at": time.Now().UTC().Format(time.RFC3339Nano),
		})
		return
	}

	// CSV
	buf := &bytes.Buffer{}
	w := csv.NewWriter(buf)
	_ = w.Write([]string{"_id", "timestamp", "agent_id", "hostname", "source", "event_type", "severity", "user", "process", "command", "raw_log"})
	for _, e := range filtered {
		_ = w.Write([]string{
			e.ID,
			e.Timestamp,
			e.AgentID,
			e.Hostname,
			e.Source,
			e.EventType,
			e.Severity,
			e.User,
			e.Process,
			e.Command,
			e.RawLog,
		})
	}
	w.Flush()

	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", "attachment; filename=events.csv")
	c.String(http.StatusOK, buf.String())
}
