// Command catalog-api serves the public shop catalog under /v1/ (read from the
// CRM and reviews over gRPC) beside the health endpoints.
//
// CRM_ADDR and REVIEWS_ADDR are required. CALL_POOL_ENABLED=true also allows
// number reservations; leave it off until a phone gateway answers pool numbers.
package main

import (
	"crypto/rand"
	"log/slog"
	"os"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "github.com/voicecrm/voicecrm/gen/go/voicecrm/v1"
	"github.com/voicecrm/voicecrm/libs/go/auth"
	"github.com/voicecrm/voicecrm/libs/go/health"
	"github.com/voicecrm/voicecrm/services/catalog-api/api"
)

func main() {
	if health.IsHealthcheck() {
		health.Main("catalog-api", "8085")
		return
	}
	dial := func(name string) *grpc.ClientConn {
		address := os.Getenv(name)
		if address == "" {
			slog.Error(name + " is required")
			os.Exit(1)
		}
		token, err := auth.ClientToken(os.Getenv)
		if err != nil {
			slog.Error("refusing to start", "err", err)
			os.Exit(1)
		}
		options := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
		if name != "NLU_ADDR" { // the ML pods take no token, so none is sent to them
			options = append(options, token)
		}
		conn, err := grpc.NewClient(address, options...)
		if err != nil {
			slog.Error("dial", "name", name, "err", err)
			os.Exit(1)
		}
		return conn
	}
	crm, reviews := dial("CRM_ADDR"), dial("REVIEWS_ADDR")
	key := make([]byte, 32)
	_, _ = rand.Read(key) // never fails; limits restart with the process
	server := &api.Server{
		CRM: pb.NewCrmServiceClient(crm), Reviews: pb.NewReviewsServiceClient(reviews),
		ClientKey: key, ProxyToken: os.Getenv("CATALOG_PROXY_TOKEN"), TTL: 15 * time.Second, Now: time.Now,
	}
	if os.Getenv("CALL_POOL_ENABLED") == "true" {
		server.Routing = pb.NewCallRoutingServiceClient(crm)
	}
	health.MainHandler("catalog-api", "8085", server.Ready, server.Handler())
}
