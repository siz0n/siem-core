package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"time"
)

type DBClient struct {
	host string
	port string
	db string
}

func NewDBClient(host, port, db string) *DBClient { // констуктор
	return &DBClient{host: host, port: port, db: db}
}

func (c *DBClient) Find(query json.RawMessage) (DBResponse, error) { // DBResponse DBClient::Find(...)
	req := DBRequest{
		Database: c.db,
		Operation: "find",
		Query: query,
	}
	return c.do(req)
}

func (c *DBClient) do(req DBRequest) (DBResponse, error) { // подключение по TCP
	var resp DBResponse

	addr := net.JoinHostPort(c.host, c.port)
	conn, err := net.DialTimeout("tcp", addr, 3*time.Second) // открытие соединения 
	if err != nil {
		return resp, fmt.Errorf("db dial: %w", err)
	}
	defer conn.Close()

	_ = conn.SetDeadline(time.Now().Add(5 * time.Second)) // _ выкидываем

	b, err := json.Marshal(req) // сереализация
	if err != nil {
		return resp, fmt.Errorf("marshal req: %w", err)
	}

	// протокол один json 1 line
	_, err = conn.Write(append(b, '\n'))
	if err != nil {
		return resp, fmt.Errorf("write: %w", err)
	}

	r := bufio.NewReader(conn) // читаем ответ
	line, err := r.ReadString('\n')
	if err != nil {
		return resp, fmt.Errorf("read: %w", err)
	}

	if err := json.Unmarshal([]byte(line), &resp); err != nil { // десериализаця
		return resp, fmt.Errorf("unmarshal resp: %w", err)
	}

	return resp, nil
}
