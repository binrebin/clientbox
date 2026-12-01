package grpcapi

import (
	"context"
	"errors"
	"regexp"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/voicecrm/voicecrm/gen/go/voicecrm/v1"
	"github.com/voicecrm/voicecrm/services/crm/internal/store"
)

var usernameRE = regexp.MustCompile(`^[a-z0-9._-]{3,64}$`)

// SetOwnerAccess creates, resets or removes an owner's sign-in.
func (s *Server) SetOwnerAccess(ctx context.Context, r *pb.SetOwnerAccessRequest) (*pb.SetOwnerAccessResponse, error) {
	if err := uuids(map[string]string{"vendor_id": r.GetVendorId()}); err != nil {
		return nil, err
	}
	if !usernameRE.MatchString(r.GetUsername()) {
		return nil, invalid("username must be 3 to 64 of a-z 0-9 . _ -")
	}
	if r.GetRevoke() {
		if err := s.Store.RemoveOwner(ctx, r.GetVendorId(), r.GetUsername()); err != nil {
			return nil, toStatus("remove owner", err)
		}
		return &pb.SetOwnerAccessResponse{}, nil
	}
	password, err := s.Store.SetOwnerPassword(ctx, r.GetVendorId(), r.GetUsername())
	if err != nil {
		return nil, toStatus("set owner access", err)
	}
	return &pb.SetOwnerAccessResponse{Password: password}, nil
}

// VerifyOwnerSession names the vendor behind a session, for the notifier's inbox.
func (s *Server) VerifyOwnerSession(ctx context.Context, r *pb.VerifyOwnerSessionRequest) (*pb.VerifyOwnerSessionResponse, error) {
	vendor, err := s.Store.Session(ctx, r.GetSessionToken(), time.Now())
	if errors.Is(err, store.ErrDenied) {
		return nil, status.Error(codes.NotFound, "no such session")
	} else if err != nil {
		return nil, toStatus("verify session", err)
	}
	return &pb.VerifyOwnerSessionResponse{VendorId: vendor}, nil
}
