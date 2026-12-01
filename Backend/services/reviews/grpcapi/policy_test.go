package grpcapi

import (
	"slices"
	"testing"

	"google.golang.org/grpc"

	pb "github.com/voicecrm/voicecrm/gen/go/voicecrm/v1"
)

func TestPolicyMatchesTheRegisteredMethods(t *testing.T) {
	srv := grpc.NewServer()
	pb.RegisterReviewsServiceServer(srv, &Server{})
	var registered, granted []string
	for service, info := range srv.GetServiceInfo() {
		for _, m := range info.Methods {
			registered = append(registered, "/"+service+"/"+m.Name)
		}
	}
	for caller, methods := range Policy() {
		granted = append(granted, methods...)
		if caller != "orchestrator" && slices.Contains(methods, reviewsRPC+"SubmitSignal") {
			t.Errorf("%s can add votes", caller)
		}
		if caller != "admin" && slices.Contains(methods, reviewsRPC+"ListVotes") {
			t.Errorf("%s can list caller hashes", caller)
		}
	}
	for _, m := range registered {
		if !slices.Contains(granted, m) {
			t.Errorf("no caller may use %s", m)
		}
	}
	for _, m := range granted {
		if !slices.Contains(registered, m) {
			t.Errorf("policy names unknown method %s", m)
		}
	}
}
