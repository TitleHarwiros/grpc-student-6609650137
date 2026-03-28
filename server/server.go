package main

import (
	"context"
	"log"
	"net"

	pb "grpc-student/studentpb" // ชื่อ module ต้องตรงกับใน go.mod

	"google.golang.org/grpc"
)

type server struct {
	pb.UnimplementedStudentServiceServer
}

// GetStudent (Task 2: เพิ่มเบอร์โทรศัพท์ลงไป)
func (s *server) GetStudent(ctx context.Context, req *pb.StudentRequest) (*pb.StudentResponse, error) {
	log.Printf("Received request for ID: %d", req.Id)
	return &pb.StudentResponse{
		Id:    req.Id,
		Name:  "Alice Johnson",
		Major: "Computer Science",
		Email: "alice@university.com",
		Phone: "081-234-5678", // เพิ่มฟิลด์ Phone ตาม Task 2
	}, nil
}

// ListStudents (Task 1: คืนค่ารายชื่อนักศึกษาหลายคน)
func (s *server) ListStudents(ctx context.Context, req *pb.Empty) (*pb.StudentListResponse, error) {
	log.Println("Received request for ListStudents")

	// Mock ข้อมูลนักศึกษาขึ้นมา 2-3 คน
	students := []*pb.StudentResponse{
		{Id: 101, Name: "Alice", Major: "CS", Email: "alice@tu.ac.th", Phone: "081-111-1111"},
		{Id: 102, Name: "Bob", Major: "IT", Email: "bob@tu.ac.th", Phone: "082-222-2222"},
	}

	return &pb.StudentListResponse{
		Student: students,
	}, nil
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterStudentServiceServer(grpcServer, &server{})

	log.Println("gRPC Server running on port 50051 (Task 1 & 2 included)")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
