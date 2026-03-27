package main

import (
	"context"
	"testing"

	pb "go_grpc/m/go-server/pb"
)

func TestGetUser(t *testing.T) {
	s := &Server{}

	resp, _ := s.GetUser(context.Background(), &pb.UserRequest{Id: "1"})
	if resp.Name != "John" {
		t.Fatalf("expected John, got %v", resp.Name)
	}
}