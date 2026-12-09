package link_client

import (
	"github.com/DALLAC/url-shortener/internal/pb/link_api"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type LinkClient struct {
	conn   *grpc.ClientConn
	client link_api.LinkServiceClient
}

func NewLinkClient(addr string) (*LinkClient, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	client := link_api.NewLinkServiceClient(conn)
	return &LinkClient{conn: conn, client: client}, nil
}
