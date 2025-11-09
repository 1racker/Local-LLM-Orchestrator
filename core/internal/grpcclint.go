package main

import (
	"context"
	"time"

	"google.golang.org/grpc"
	pb "github.com/1racker/local-llm-orchestrator/core/proto"
)

type AIClient struct { conn *grpc.ClientConn; cli pb.AIWorkerClient }

func NewAIClient(addr string) (*AIClient, error) {
	c, err := grpc.Dial(addr, grpc.WithInsecure(), grpc.WithBlock(), grpc.WithTimeout(3*time.Second))
	if err != nil { 
		return nil, err
	}
	return &AIClient{conn: c, cli: pb.NewAIWorkerClient(c)}, nil
}

func (a *AIClient) Infer(ctx context.Context, jobID int64, prompt, model string) (*pb.InferResponse, error) {
	req := &pb.InferRequest{JobID: jobID, Prompt: prompt, Model: model}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	return a.cli.Infer(ctx, req)
}

func (a *AIClient) Close() error {
	return a.conn.Close()
}