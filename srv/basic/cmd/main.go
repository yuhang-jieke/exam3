package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	__ "github.com/yuhang-jieke/exam3/proto"
	"github.com/yuhang-jieke/exam3/srv/basic/inits"
	"github.com/yuhang-jieke/exam3/srv/handler/server"
	"google.golang.org/grpc"
)

var (
	port = flag.Int("port", 8081, "The server port")
)

func main() {
	flag.Parse()

	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", *port))
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	s := grpc.NewServer()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	__.RegisterEcommerceServiceServer(s, &server.Server{})
	go func() {
		log.Printf("server listening at %v", lis.Addr())
		if err := s.Serve(lis); err != nil {
			log.Fatalf("failed to serve: %v", err)
		}
	}()

	<-quit
	s.GracefulStop()
	inits.ConsulDeregister()
	log.Println("注册服务已完全停止")
}
