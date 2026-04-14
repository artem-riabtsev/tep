package main

import (
	"context"
	"log"
	"net"

	"config-analyzer/api/proto"
	"config-analyzer/internal/analyzer"
	"config-analyzer/internal/config"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type server struct {
	proto.UnimplementedAnalyzerServiceServer
}

func (s *server) Analyze(ctx context.Context, req *proto.AnalyzeRequest) (*proto.AnalyzeResponse, error) {
	log.Println("Получен запрос")
	log.Printf("Format: %s", req.Format)

	cfg, err := config.Parse([]byte(req.Config), req.Format)
	if err != nil {
		return nil, err
	}

	issues := analyzer.Analyze(cfg)

	var pbIssues []*proto.Issue
	for _, issue := range issues {
		pbIssues = append(pbIssues, &proto.Issue{
			Severity:       string(issue.Severity),
			RuleName:       issue.RuleName,
			Description:    issue.Description,
			Recommendation: issue.Recommendation,
		})
	}

	return &proto.AnalyzeResponse{Issues: pbIssues}, nil
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	s := grpc.NewServer()
	proto.RegisterAnalyzerServiceServer(s, &server{})
	reflection.Register(s)

	log.Println("gRPC-сервер запущен на :50051")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
