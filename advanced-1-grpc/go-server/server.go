package main

import "context"
import pb "go_grpc/m/go-server/pb"

type Server struct {
	pb.UnimplementedUserServiceServer
}

func (s *Server) GetUser(ctx context.Context, req *pb.UserRequest) (*pb.UserResponse, error) {
	if req.Id == "1" {
		return &pb.UserResponse{
			Id:    "1",
			Name:  "John",
			Email: "john@example.com",
		}, nil
	}
	return &pb.UserResponse{}, nil
}