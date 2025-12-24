package main

import (
	"context"
	"log"
	"time"

	pb "client/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {

	conn, err := grpc.Dial("localhost:8081", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("failed to connect: %v", err)
	}
	defer conn.Close()

	client := pb.NewNotesClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	notes := []struct {
		ID          string
		Description string
	}{
		{"grpcnote1", "Заметка 1 от gRPC"},
		{"grpcnote2", "Заметка 2 от gRPC"},
		{"grpcnote3", "Заметка 3 от gRPC"},
	}

	for _, n := range notes {
		_, err := client.Create(ctx, &pb.Note{Id: n.ID, Description: n.Description})
		if err != nil {
			log.Printf("failed to create %s: %v", n.ID, err)
			continue
		}
		log.Printf("created %s successfully", n.ID)
	}

	stream, err := client.List(ctx, &pb.Empty{})
	if err != nil {
		log.Fatalf("failed to list notes: %v", err)
	}

	log.Println("All notes from gRPC server:")
	for {
		note, err := stream.Recv()
		if err != nil {
			break
		}
		log.Printf("ID=%s, Description=%s", note.Id, note.Description)
	}
}
