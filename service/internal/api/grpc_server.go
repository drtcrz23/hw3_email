package api

import (
	"context"
	"time"
	pb "service/proto"
	"service/internal/notes"

	"google.golang.org/grpc"
)

type grpcSrv struct {
	pb.UnimplementedNotesServer
	svc *notes.Service
}

func RegisterGRPC(s *grpc.Server, svc *notes.Service) {
	pb.RegisterNotesServer(s, &grpcSrv{svc: svc})
}

// Unary interceptor to set timeout on context for gRPC requests (see middleware usage in main)
func GRPCTimeoutUnaryInterceptor(timeoutContext time.Duration) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		ctx, cancel := context.WithTimeout(ctx, timeoutContext)
		defer cancel()
		return handler(ctx, req)
	}
}

func (g *grpcSrv) Create(ctx context.Context, n *pb.Note) (*pb.Empty, error) {
	return &pb.Empty{}, g.svc.Create(ctx, &notes.Note{ID: n.Id, Description: n.Description})
}

func (g *grpcSrv) Get(ctx context.Context, r *pb.IdRequest) (*pb.Note, error) {
	n, err := g.svc.Get(ctx, r.Id)
	if err != nil {
		return nil, err
	}
	return &pb.Note{Id: n.ID, Description: n.Description}, nil
}

func (g *grpcSrv) List(e *pb.Empty, stream pb.Notes_ListServer) error {
	list, err := g.svc.List(stream.Context())
	if err != nil {
		return err
	}
	for _, n := range list {
		if err := stream.Send(&pb.Note{Id: n.ID, Description: n.Description}); err != nil {
			return err
		}
	}
	return nil
}

func (g *grpcSrv) Update(ctx context.Context, n *pb.Note) (*pb.Empty, error) {
	return &pb.Empty{}, g.svc.Update(ctx, &notes.Note{ID: n.Id, Description: n.Description})
}

func (g *grpcSrv) Delete(ctx context.Context, r *pb.IdRequest) (*pb.Empty, error) {
	return &pb.Empty{}, g.svc.Delete(ctx, r.Id)
}
