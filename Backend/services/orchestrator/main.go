// Command orchestrator runs the order of a call (package callflow). No phone
// gateway exists yet, so the only way in is the text call simulator:
//
//	CALL_SIM_ENABLED=true   serve POST /v1/sim/call (local testing only: it can
//	                        create tickets and votes for any caller number)
//
// With it, CRM_ADDR, REVIEWS_ADDR and NLU_ADDR are required. Without it the
// service only answers health checks.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "github.com/voicecrm/voicecrm/gen/go/voicecrm/v1"
	"github.com/voicecrm/voicecrm/libs/go/auth"
	"github.com/voicecrm/voicecrm/libs/go/health"
	"github.com/voicecrm/voicecrm/services/orchestrator/callflow"
)

func main() {
	if health.IsHealthcheck() || os.Getenv("CALL_SIM_ENABLED") != "true" {
		health.Main("orchestrator", "8082")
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
	crm := dial("CRM_ADDR")
	flow := &callflow.Flow{
		Routing: pb.NewCallRoutingServiceClient(crm), CRM: pb.NewCrmServiceClient(crm),
		NLU: pb.NewNluServiceClient(dial("NLU_ADDR")), Reviews: pb.NewReviewsServiceClient(dial("REVIEWS_ADDR")),
		Now: time.Now,
	}
	slog.Warn("text call simulator is on: local testing only")
	health.MainHandler("orchestrator", "8082", func(context.Context) error { return nil }, simulator(flow))
}

func simulator(flow *callflow.Flow) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/sim/call", func(w http.ResponseWriter, r *http.Request) {
		// A cross-site HTML form cannot send this type.
		if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
			http.Error(w, "send application/json", http.StatusUnsupportedMediaType)
			return
		}
		var call callflow.Call
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 200_000)).Decode(&call); err != nil {
			http.Error(w, "invalid call", http.StatusBadRequest)
			return
		}
		result, err := flow.Run(r.Context(), call)
		if errors.Is(err, callflow.ErrBadCall) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		} else if err != nil {
			slog.Error("simulated call", "err", err)
			http.Error(w, "the call could not be routed", http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(result)
	})
	return mux
}
