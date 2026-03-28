package main

import (
	"context"
	"log"
	"net"

	pb "grpc-student/studentpb"

	"google.golang.org/grpc"
)

type server struct {
	pb.UnimplementedStudentServiceServer
}

func (s *server) GetStudent(ctx context.Context, req *pb.StudentRequest) (*pb.StudentResponse, error) {

	log.Printf("Received request for student ID: %d", req.Id)

	// Mock data
	return &pb.StudentResponse{
		Id:    req.Id,
		Name:  "Alice Johnson",
		Major: "Computer Science",
		Email: "alice@university.com",
		Phone: "055-555-5555",
	}, nil
}

func (s *server) ListStudents(ctx context.Context, req *pb.Empty) (*pb.StudentListResponse, error) {
	students := []*pb.StudentResponse{
		{
			Id:    101,
			Name:  "Somsak Saetang",
			Major: "IT",
			Email: "somsak@example.com",
			Phone: "081-234-5678",
		},
		{
			Id:    102,
			Name:  "Somchai Dee-ngam",
			Major: "Computer Science",
			Email: "somchai@test.com",
			Phone: "089-999-8888",
		},
		{
			Id:    103,
			Name:  "Kanyarat Rakrian",
			Major: "Software Engineering",
			Email: "kanyarat@univ.ac.th",
			Phone: "062-111-2222",
		},
	}

	return &pb.StudentListResponse{
		Student: students,
	}, nil
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	s := grpc.NewServer()
	pb.RegisterStudentServiceServer(s, &server{})
	log.Println("Server is running on port :50051")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
