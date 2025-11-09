package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"time"
	"github.com/go-redis/redis/v9"
)

func startDispatcher(ctx context.Context) {
	fmt.Println("dispatcher started")
	for {
		val, err := rdb.BRPop(ctx, 5*time.Second, "llo:queue").Result()
		if err != nil {
			// timeout or error; continue
			continue
		}
		if len(val) < 2 { continue }
		idStr := val[1]
		id, _ := strconv.ParseInt(idStr, 10, 64)
		// fetch job
		row := db.QueryRow(`SELECT prompt, model FROM job WHERE id=$1`, id)
		var prompt, model string
		if err := row.Scan(&prompt, &model); err != nil {
			log.Println("job fetch err", err); continue
		}
		// call ai grpc
		resp, err := aiClient.Infer(ctx, id, prompt, model)
		if err != nil {
			log.Println("ai infer err", err)
			// update job failed
			_, _ = db.Exec(`UPDATE job SET status=$1, result=$2 WHERE id=$3`, "failed", err.Error(), id)
			continue
		}
		if resp.Ok {
			_, _ = db.Exec(`UPDATE job SET status=$1, result=$2 WHERE id=$3`, "done", resp.Result, id)
		} else {
			_, _ = db.Exec(`UPDATE job SET status=$1, result=$2 WHERE id=$3`, "failed", resp.Error, id)
		}
		// small sleep to avoid tight loop
		time.Sleep(10 * time.Millisecond)
	}
}