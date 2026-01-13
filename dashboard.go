package main

import (
	"encoding/json"
	"fmt" // строки
	"net/http"
	"sort" // atoi
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

func RegisterDashboardRoutes(r *gin.RouterGroup, db *DBClient) {
	r.GET("/dashboard/active-agents", func(c *gin.Context) { dashActiveAgents(c, db) })
	r.GET("/dashboard/last-logins", func(c *gin.Context) { dashLastLogins(c, db) })
	r.GET("/dashboard/hosts", func(c *gin.Context) { dashHosts(c, db) })
	r.GET("/dashboard/top-types", func(c *gin.Context) { dashTopTypes(c, db) })
	r.GET("/dashboard/severity", func(c *gin.Context) { dashSeverity(c, db) })
	r.GET("/dashboard/top-users", func(c *gin.Context) { dashTopUsers(c, db) })
	r.GET("/dashboard/top-processes", func(c *gin.Context) { dashTopSources(c, db) }) 
	r.GET("/dashboard/events-by-hour", func(c *gin.Context) { dashByHour(c, db) })
}


func windowParam(c *gin.Context, def int) (hours int, all bool) { // для отоброжения времени 
	w := c.DefaultQuery("window", strconv.Itoa(def))

	if strings.EqualFold(strings.TrimSpace(w), "all") {
		return 0, true
	}

	h, err := strconv.Atoi(w)
	if err != nil || h < 1 { // nil = alltime
		return def, false
	}
	if h > 168 {
		h = 168
	}
	return h, false
}

func fetchWindowEvents(db *DBClient, hours int, all bool) ([]Event, error) { // брать значение из бд
	var q map[string]any

	if all {
		// {} = без фильтра, то есть “все события”
		q = map[string]any{}
	} else {
		q = map[string]any{
			"timestamp": map[string]any{"$gt": ISOFromNowMinusHours(hours)},
		}
	}

	b, _ := json.Marshal(q)

	resp, err := db.Find(b)
	if err != nil {
		return nil, err
	}
	if resp.Status != "success" {
		return nil, fmt.Errorf("db status: %s", resp.Status)
	}

	var items []Event
	_ = json.Unmarshal(resp.Data, &items)
	return items, nil
}


// 1) актив акенты

func dashActiveAgents(c *gin.Context, db *DBClient) {
	hours, all := windowParam(c, 24)

	items, err := fetchWindowEvents(db, hours, all)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}

	last := map[string]time.Time{}
	host := map[string]string{} // agent -> hostname last seen

	for _, e := range items {
		t := e.ParsedTimeUTC()
		if t.IsZero() {
			continue
		}
		if cur, ok := last[e.AgentID]; !ok || t.After(cur) {
			last[e.AgentID] = t
			host[e.AgentID] = e.Hostname
		}
	}

	type row struct {
		AgentID  string `json:"agent_id"`
		Hostname string `json:"hostname"`
		LastSeen string `json:"last_seen"`
	}

	out := make([]row, 0, len(last))
	for aid, t := range last {
		out = append(out, row{
			AgentID:  aid,
			Hostname: host[aid],
			LastSeen: t.Format(time.RFC3339Nano),
		})
	}

	
	sort.Slice(out, func(i, j int) bool {
		if out[i].LastSeen != out[j].LastSeen {
			return out[i].LastSeen > out[j].LastSeen
		}
		return out[i].AgentID < out[j].AgentID
	})

	c.JSON(http.StatusOK, gin.H{"items": out})
}


// 2) ласт логин

func dashLastLogins(c *gin.Context, db *DBClient) {
	hours, all := windowParam(c, 24)

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	items, err := fetchWindowEvents(db, hours, all)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}

	type loginRow struct {
		Timestamp string `json:"timestamp"`
		User      string `json:"user"`
		Hostname  string `json:"hostname"`
		Source    string `json:"source"`
		EventType string `json:"event_type"`
		Success   bool   `json:"success"`
		RawLog    string `json:"raw_log"`
	}

	rows := make([]loginRow, 0, limit*2)
	for _, e := range items {
	
		if e.Source == "auditd" && (e.EventType == "USER_ACCT" || e.EventType == "USER_START" || e.EventType == "USER_AUTH") {
			success := contains(e.RawLog, "res=success") || contains(e.RawLog, "success")
			rows = append(rows, loginRow{
				Timestamp: e.Timestamp,
				User:      e.User,
				Hostname:  e.Hostname,
				Source:    e.Source,
				EventType: e.EventType,
				Success:   success,
				RawLog:    e.RawLog,
			})
		}
	}


	sort.Slice(rows, func(i, j int) bool {
		ti, _ := time.Parse(time.RFC3339Nano, rows[i].Timestamp)
		tj, _ := time.Parse(time.RFC3339Nano, rows[j].Timestamp)
		if !ti.Equal(tj) {
			return ti.After(tj)
		}
		if rows[i].User != rows[j].User {
			return rows[i].User < rows[j].User
		}
		return rows[i].EventType < rows[j].EventType
	})

	if len(rows) > limit {
		rows = rows[:limit]
	}

	c.JSON(http.StatusOK, gin.H{"items": rows})
}


// 3) хосты

func dashHosts(c *gin.Context, db *DBClient) {
	hours, all := windowParam(c, 24)

	items, err := fetchWindowEvents(db, hours, all)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}

	m := map[string]int{}
	for _, e := range items {
		h := strings.TrimSpace(e.Hostname)
		if h == "" {
			h = "unknown"
		}
		m[h]++
	}

	type row struct {
		Hostname string `json:"hostname"`
		Count    int    `json:"count"`
	}

	out := make([]row, 0, len(m))
	for k, v := range m {
		out = append(out, row{Hostname: k, Count: v})
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Hostname < out[j].Hostname
	})

	c.JSON(http.StatusOK, gin.H{"items": out})
}


// 4) топ типов

func dashTopTypes(c *gin.Context, db *DBClient) {
	hours, all := windowParam(c, 24)

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	items, err := fetchWindowEvents(db, hours, all)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}

	m := map[string]int{}
	for _, e := range items {
		k := strings.TrimSpace(e.EventType)
		if k == "" {
			k = "unknown"
		}
		m[k]++
	}

	type row struct {
		Key   string `json:"event_type"`
		Count int    `json:"count"`
	}
	out := make([]row, 0, len(m))
	for k, v := range m {
		out = append(out, row{Key: k, Count: v})
	}

	
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Key < out[j].Key
	})

	if len(out) > limit {
		out = out[:limit]
	}

	c.JSON(http.StatusOK, gin.H{"items": out})
}


// 5) Severity 

func dashSeverity(c *gin.Context, db *DBClient) {
	hours, all := windowParam(c, 24)

	items, err := fetchWindowEvents(db, hours, all)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}

	m := map[string]int{}
	for _, e := range items {
		s := strings.TrimSpace(e.Severity)
		if s == "" {
			s = "unknown"
		}
		m[s]++
	}

	// map не гарантирует порядок — для диаграммы обычно норм,
	// если хочешь строго — скажи, сделаю slice.
	c.JSON(http.StatusOK, gin.H{"items": m})
}


// 6) топ юзеров

func dashTopUsers(c *gin.Context, db *DBClient) {
	hours, all := windowParam(c, 24)

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	items, err := fetchWindowEvents(db, hours, all)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}

	m := map[string]int{}

	for _, e := range items {
		u := strings.TrimSpace(e.User)
		if u == "" {
			continue
		}

		// root отдельно
		if u == "root" {
			m["root"]++
			continue
		}

		if u == "gdm" {
			continue
		}

		// убрать мусорные форматы "auid:1000", "uid:1000"
		if strings.HasPrefix(u, "auid:") || strings.HasPrefix(u, "uid:") {
			continue
		}

		m[u]++
	}

	type row struct {
		User  string `json:"user"`
		Count int    `json:"count"`
	}

	out := make([]row, 0, len(m))
	for k, v := range m {
		out = append(out, row{User: k, Count: v})
	}

	
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].User < out[j].User
	})

	if len(out) > limit {
		out = out[:limit]
	}

	c.JSON(http.StatusOK, gin.H{"items": out})
}


// 7) Top sources 

func dashTopSources(c *gin.Context, db *DBClient) {
	hours, all := windowParam(c, 24)

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	items, err := fetchWindowEvents(db, hours, all)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}

	m := map[string]int{}
	for _, e := range items {
		src := strings.TrimSpace(e.Source)
		if src == "" {
			src = "unknown"
		}
		m[src]++
	}

	type row struct {
		Source string `json:"source"`
		Count  int    `json:"count"`
	}

	out := make([]row, 0, len(m))
	for k, v := range m {
		out = append(out, row{Source: k, Count: v})
	}

	
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Source < out[j].Source
	})

	if len(out) > limit {
		out = out[:limit]
	}

	c.JSON(http.StatusOK, gin.H{"items": out})
}


// 8) ивенты по часам

func dashByHour(c *gin.Context, db *DBClient) {
	hours, all := windowParam(c, 24)

	items, err := fetchWindowEvents(db, hours, all)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}

	now := time.Now().UTC()

	// если all-time: построим ряд только по часам, которые реально встречаются 
	if all {
		counts := map[string]int{}
		minT := time.Time{}
		maxT := time.Time{}

		for _, e := range items {
			t := e.ParsedTimeUTC()
			if t.IsZero() {
				continue
			}
			h := t.UTC().Truncate(time.Hour)
			key := h.Format(time.RFC3339)
			counts[key]++

			if minT.IsZero() || h.Before(minT) {
				minT = h
			}
			if maxT.IsZero() || h.After(maxT) {
				maxT = h
			}
		}

		type point struct {
			Hour  string `json:"hour"`
			Count int `json:"count"`
		}
		out := make([]point, 0, len(counts))

		// если вообще нет нормальных timestamp
		if minT.IsZero() || maxT.IsZero() {
			c.JSON(http.StatusOK, gin.H{"items": out})
			return
		}

		// защитимся от безумного диапазона: максимум 30 дней точек при all-time
		if maxT.Sub(minT) > 30*24*time.Hour {
			minT = maxT.Add(-30 * 24 * time.Hour)
		}

		for cur := minT; !cur.After(maxT); cur = cur.Add(time.Hour) {
			key := cur.Format(time.RFC3339)
			out = append(out, point{Hour: key, Count: counts[key]})
		}

		c.JSON(http.StatusOK, gin.H{"items": out})
		return
	}

	// обычный режим окна hours
	start := now.Add(-time.Duration(hours) * time.Hour)

	counts := map[string]int{}
	for _, e := range items {
		t := e.ParsedTimeUTC()
		if t.IsZero() || t.Before(start) || t.After(now) {
			continue
		}
		h := t.UTC().Truncate(time.Hour).Format(time.RFC3339)
		counts[h]++
	}

	type point struct {
		Hour  string `json:"hour"`
		Count int    `json:"count"`
	}
	out := make([]point, 0, hours+1)

	cur := start.Truncate(time.Hour)
	end := now.Truncate(time.Hour)

	for !cur.After(end) {
		key := cur.Format(time.RFC3339)
		out = append(out, point{Hour: key, Count: counts[key]})
		cur = cur.Add(time.Hour)
	}

	c.JSON(http.StatusOK, gin.H{"items": out})
}

func contains(s, sub string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(sub))
}
