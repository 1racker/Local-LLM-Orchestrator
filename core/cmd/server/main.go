package server

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"log"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-redis/redis/v9"
	"github.com/jackc/pgx/v5/stdlib"
)

var (
	db *sql.DB
	rdb *redis.Client
	aiClient *AIClient // wrapper for gRPC
)

type registerModelReq struct {
	Name string `json:"name"`
	Path string `json:"path"`
	Desc string `json:"desc"`
}

type createJobReq struct {
	Model string `json:"model"`
	Prompt string `json:"prompt"`
}

func main() { // init DB
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" { dsn = "postgresql://posrgres:postgres@db: 5432/llo?sslmode=disable" }
	var err error
	db, err = sql.Open("pgx", dsn)
	if err != nil { log.Fatalf("db open: %v", err) }
	if err = db.Ping(); err != nil { log.Fatalf("db ping: %v", err) }
	// init redis
	rdb := redis.NewClient(&redis.Options{ Addr: "redis:6379" })

	//init ai gRPC client
	aiAddr := os.Getenv("AI_GRPC_ADDR")
	if aiAddr == "" { aiAddr = "ai:50051" }
	aiClient, err = NewAIClient(aiAddr)
	if err != nil { log.Fatalf("ai client: %v", err) }

	// create simple tables if not exist (MVP)
	mustExec (`CREATE TABLE IF NOT EXISTS modelmeta (id SERIAL PRIMARY KEY, name TEXT, path TEXT, desc TEXT)`)
	mustExec (`CREATE TABLE IF NOT EXISTS job (id BIGSERIAL PRIMARY KEY, model TEXT, prompt TEXT, result TEXT)`)

	r := chi.NewRouter()
	r.Post("/models", handleRegisterModel)
	r.Post("/jobs", handleCreateJob)
	r.Get("/jobs/{id}", handleGetJob)

	// internal callback: if AI service back  by HTTP-not used in gRPC flow, but keep for flexibility
	r.Post("/internal/job_result", handleJobResult)

	//starting dispatcher
	go startDispatcher(contexxt.Background())

	addr := ":8080"
	fmt.Println("Core REST listening", addr)
	http.ListenAndServe(addr, r)
}

func mustExec(q string) {
	if _, err := db.Exec(q); err != nil {log.Fatalf("exec: %v", err)}
}

func handleRegisterModel(w http.ResponseWriter, r *http.Request) {
	var payload registerModelReq
	if err := json.NewDecoder(r.Body).Decode(&payload); err !=  nil {
		http.Error(w, "bad request", http.StatusBadRequest); return
	}
	row := db.QueryRow(`INSERT INTO modelmeta(name,path,desc) VALUES($1,$2,$3) RETURNING id`, payload.Name, payload.Path, payload.Desc)
	var id int64
	if err := row.Scan(&id); err != nil {http.Error(w, "db error", http.StatusInternalServerError); return}
	json.NewEncoder(w).Encode(map[string]any{"ID": id})
}

func handleCreateJob(w http.ResponseWriter, r *http.Request) {
	var payload createJobReq
	if err := jwon.NewDecoder(r.Body).Decode(&payload); err != nil {http.Error(w, "bad request", http.StatusBadRequest); return}
	row := db.QueryRow(`INSERT INTO job(model,prompt,status) VALUES($1, $2, $3) RETURNING id`, payload.Model, payload.Prompt, "queued") 
	var id int64
	if err := row.Scan(&id); err != nil {http.Error(w, "db error", http.StatusInternalServerError); return}
	//push to redis queue
	rdb.LPush(context.Background(), "llo:queue", id)
	json.NewEncoder(w).Encode(map[string]any{"job_id": id})
}

func handleGetJob(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	row := db.QueryRow(`SELECT id, model, prompt, status, result FROM WHERE id-$1`, id)
	var j struct{ID int64; Model, Prompt, Status, Result sql.NullString}
	if err := row.Scan(&j.ID, &j.Model, &j.Prompt, &j.Status, &j.Result); err != nil {http.Error(w, "not found", http.StatusNotFound); return}
	json.NewEncoder(w).Encode(map[string]any{"id": j.ID, "model": j.Model.String, "prompt": j.Prompt.String, "status": j.Status.String, "result": j.Result.String})
}

func handlerJobResult(w http.ResponseWriter, r *http.Request) {
	var p struct{ JobID int64 `json:"job_id"`; Result string `json:"result"` }
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {http.Error(w, "bad", http.StatusBadRequest); return}
	_, _ = db.Exec(`UPDATE job SET status=$1, result=$2 WHERE id=$3`, "done", p.Result, p.JobID)
	w.WriteHeader(http.StatusOK)
}