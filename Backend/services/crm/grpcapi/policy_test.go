package grpcapi

import (
	"slices"
	"testing"

	"google.golang.org/grpc"
)

// A new method must be given to someone on purpose, and a typo in the policy
// must not pass silently.
func TestPolicyMatchesTheRegisteredMethods(t *testing.T) {
	srv := grpc.NewServer()
	(&Server{}).Register(srv)
	(&Routing{}).Register(srv)
	var registered []string
	for service, info := range srv.GetServiceInfo() {
		for _, m := range info.Methods {
			registered = append(registered, "/"+service+"/"+m.Name)
		}
	}
	var granted []string
	for _, methods := range Policy() {
		granted = append(granted, methods...)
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
	// Admin calls are for the operator alone.
	for caller, methods := range Policy() {
		for _, m := range methods {
			if caller != "admin" && len(m) > len(adminRPC) && m[:len(adminRPC)] == adminRPC {
				t.Errorf("%s was given admin method %s", caller, m)
			}
		}
	}
}
