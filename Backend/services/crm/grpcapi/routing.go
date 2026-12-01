package grpcapi

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"log/slog"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/voicecrm/voicecrm/gen/go/voicecrm/v1"
	"github.com/voicecrm/voicecrm/libs/go/phone"
	"github.com/voicecrm/voicecrm/libs/go/tenancy"
	"github.com/voicecrm/voicecrm/services/crm/internal/numberpool"
)

const maxPoolBatch = 1000

// ScanAndCallPrompt is the cached prompt for a rejected call (docs/flows/pool_prompts.yaml).
const ScanAndCallPrompt = "pool.scan_and_call"

// Routing serves CallRoutingService.
type Routing struct {
	pb.UnimplementedCallRoutingServiceServer
	Pool    *numberpool.Pool
	HashKey []byte
	Now     func() time.Time
}

// Register adds the service to srv.
func (s *Routing) Register(srv *grpc.Server) { pb.RegisterCallRoutingServiceServer(srv, s) }

func (s *Routing) hash(label, v string) string {
	m := hmac.New(sha256.New, s.HashKey)
	m.Write([]byte(label + "\x00" + v))
	return hex.EncodeToString(m.Sum(nil))
}

// caller returns the caller hash, or "" for a withheld or unusable number.
func (s *Routing) caller(raw string) string {
	h, err := phone.Hash(s.HashKey, raw)
	if err != nil {
		return ""
	}
	return h
}

func poolNumber(raw string) (string, error) {
	n, err := phone.Normalize(raw)
	if err != nil {
		return "", invalid("pool_number is not a phone number")
	}
	return n, nil
}

func (s *Routing) ReserveNumber(ctx context.Context, r *pb.ReserveNumberRequest) (*pb.ReserveNumberResponse, error) {
	if !tenancy.IsUUID(r.GetBranchId()) {
		return nil, invalid("branch_id must be a UUID")
	}
	if n := len(r.GetClientKey()); n < 16 || n > 128 {
		return nil, invalid("client_key must be 16 to 128 characters")
	}
	res, err := s.Pool.Reserve(ctx, r.GetBranchId(), s.hash("client", r.GetClientKey()), s.Now())
	switch {
	case errors.Is(err, numberpool.ErrNoShop):
		return nil, status.Error(codes.NotFound, "shop not found")
	case errors.Is(err, numberpool.ErrRateLimited):
		return nil, status.Error(codes.ResourceExhausted, "too many requests, try again shortly")
	case errors.Is(err, numberpool.ErrPoolFull):
		slog.Warn("number pool is full")
		return nil, status.Error(codes.Unavailable, "all lines are busy, try again in a minute")
	case err != nil:
		return nil, toStatus("reserve number", err)
	}
	return &pb.ReserveNumberResponse{
		Number: res.Number, ExpiresAtMs: uint64(res.ExpiresAt.UnixMilli()), DialByMs: uint64(res.DialBy.UnixMilli()),
		DialWithinSeconds: uint32(s.Pool.Config.DialWithin / time.Second),
	}, nil
}

func (s *Routing) RouteCall(ctx context.Context, r *pb.RouteCallRequest) (*pb.RouteCallResponse, error) {
	n, err := poolNumber(r.GetPoolNumber())
	if err != nil {
		return nil, err
	}
	route, err := s.Pool.Route(ctx, n, s.caller(r.GetCallerNumber()), s.Now())
	if err != nil {
		return nil, toStatus("route call", err)
	}
	out := &pb.RouteCallResponse{Matched: route.Matched, VendorId: route.VendorID, BranchId: route.BranchID,
		CallId: uint64(route.CallID), Reason: route.Reason}
	if route.Matched {
		out.CallerHash = s.caller(r.GetCallerNumber())
	} else {
		out.PromptKey = ScanAndCallPrompt
	}
	return out, nil
}

func (s *Routing) EndCall(ctx context.Context, r *pb.EndCallRequest) (*pb.EndCallResponse, error) {
	n, err := poolNumber(r.GetPoolNumber())
	if err != nil {
		return nil, err
	}
	if err := s.Pool.End(ctx, n, int64(r.GetCallId()), s.Now()); err != nil {
		return nil, toStatus("end call", err)
	}
	return &pb.EndCallResponse{}, nil
}

func (s *Routing) AddPoolNumbers(ctx context.Context, r *pb.AddPoolNumbersRequest) (*pb.AddPoolNumbersResponse, error) {
	if len(r.GetNumbers()) == 0 || len(r.GetNumbers()) > maxPoolBatch {
		return nil, invalid("give 1 to 1000 numbers")
	}
	out := make([]string, 0, len(r.GetNumbers()))
	for _, raw := range r.GetNumbers() {
		n, err := phone.Normalize(raw)
		if err != nil {
			return nil, invalid("%q is not a phone number", raw)
		}
		out = append(out, n)
	}
	if err := s.Pool.AddNumbers(ctx, out); err != nil {
		return nil, toStatus("add pool numbers", err)
	}
	return &pb.AddPoolNumbersResponse{}, nil
}

func (s *Routing) GetPoolStats(ctx context.Context, _ *pb.GetPoolStatsRequest) (*pb.GetPoolStatsResponse, error) {
	st, err := s.Pool.Stats(ctx, s.Now())
	if err != nil {
		return nil, toStatus("pool stats", err)
	}
	return &pb.GetPoolStatsResponse{Total: uint32(st.Total), Free: uint32(st.Free), Reserved: uint32(st.Reserved),
		InCall: uint32(st.InCall), Retired: uint32(st.Retired)}, nil
}
