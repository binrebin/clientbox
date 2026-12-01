// Package grpcapi serves voicecrm.v1.CrmService and CrmAdminService.
//
// Callers are authenticated and limited to their methods by libs/go/auth (see
// Policy). A caller allowed to name a vendor is trusted to name the right one;
// row-level security protects against bugs here. Owners never use this port.
package grpcapi

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/voicecrm/voicecrm/gen/go/voicecrm/v1"
	"github.com/voicecrm/voicecrm/libs/go/phone"
	"github.com/voicecrm/voicecrm/libs/go/tenancy"
	"github.com/voicecrm/voicecrm/services/crm/internal/kb"
	"github.com/voicecrm/voicecrm/services/crm/internal/store"
)

const (
	maxShort = 200
	maxLong  = 2000
)

var (
	langRE   = regexp.MustCompile(`^[a-z]{2,3}(-[A-Z]{2})?$`)
	kinds    = []string{"complaint", "service_request", "callback", "message"}
	statuses = []string{"open", "in_progress", "closed"}
)

// Server implements both services.
type Server struct {
	pb.UnimplementedCrmServiceServer
	pb.UnimplementedCrmAdminServiceServer
	Store   *store.Store
	HashKey []byte // for caller hashes; must match every service that hashes
}

// Register adds both services to srv.
func (s *Server) Register(srv *grpc.Server) {
	pb.RegisterCrmServiceServer(srv, s)
	pb.RegisterCrmAdminServiceServer(srv, s)
}

func invalid(format string, a ...any) error {
	return status.Error(codes.InvalidArgument, fmt.Sprintf(format, a...))
}

// toStatus hides internal errors, which may quote data, from clients.
func toStatus(op string, err error) error {
	switch {
	case errors.Is(err, store.ErrNotFound):
		return status.Error(codes.NotFound, "not found")
	case errors.Is(err, store.ErrExists), errors.Is(err, store.ErrConflict):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, store.ErrInvalid), errors.Is(err, tenancy.ErrBadVendor):
		return invalid("invalid reference or value")
	}
	slog.Error(op, "err", err)
	return status.Error(codes.Internal, "internal error")
}

// text validates "name=value" fields: required ones are non-blank, all bounded.
func text(max int, required bool, fields map[string]string) error {
	for name, v := range fields {
		if required && strings.TrimSpace(v) == "" {
			return invalid("%s is required", name)
		}
		if utf8.RuneCountInString(v) > max || strings.ContainsRune(v, 0) || !utf8.ValidString(v) {
			return invalid("%s is too long or not valid text", name)
		}
	}
	return nil
}

func uuids(fields map[string]string) error {
	for name, v := range fields {
		if !tenancy.IsUUID(v) {
			return invalid("%s must be a UUID", name)
		}
	}
	return nil
}

func newUUID() string {
	var b [16]byte
	_, _ = rand.Read(b[:]) // never fails
	b[6], b[8] = b[6]&0x0f|0x40, b[8]&0x3f|0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
}

// ResolveNumber routes an inbound call by the dialled number.
func (s *Server) ResolveNumber(ctx context.Context, r *pb.ResolveNumberRequest) (*pb.ResolveNumberResponse, error) {
	did, err := phone.Normalize(r.GetDialedNumber())
	if err != nil {
		return nil, invalid("dialed_number is not a phone number")
	}
	route, err := s.Store.ResolveNumber(ctx, did)
	if err != nil {
		return nil, toStatus("resolve number", err)
	}
	return &pb.ResolveNumberResponse{
		VendorId: route.VendorID, BranchId: route.BranchID,
		DefaultLang: route.DefaultLang, DisplayName: route.DisplayName,
	}, nil
}

// AnswerFromKnowledgeBase returns a stored answer word for word, or found=false.
func (s *Server) AnswerFromKnowledgeBase(ctx context.Context, r *pb.AnswerFromKnowledgeBaseRequest) (*pb.AnswerFromKnowledgeBaseResponse, error) {
	if !langRE.MatchString(r.GetLang()) {
		return nil, invalid("lang must look like en or hi-IN")
	}
	if err := errors.Join(uuids(map[string]string{"vendor_id": r.GetVendorId()}),
		text(maxLong, true, map[string]string{"question": r.GetQuestion()})); err != nil {
		return nil, invalid("%v", err)
	}
	entries, err := s.Store.FAQs(ctx, r.GetVendorId(), r.GetLang())
	if err != nil {
		return nil, toStatus("read faqs", err)
	}
	e, ok := kb.Find(r.GetQuestion(), entries)
	if !ok {
		return &pb.AnswerFromKnowledgeBaseResponse{}, nil
	}
	return &pb.AnswerFromKnowledgeBaseResponse{Found: true, Answer: e.Answer, SourceId: e.ID}, nil
}

// CreateTicket records a complaint, request, callback or saved message.
func (s *Server) CreateTicket(ctx context.Context, r *pb.CreateTicketRequest) (*pb.CreateTicketResponse, error) {
	if !slices.Contains(kinds, r.GetKind()) {
		return nil, invalid("kind must be one of %v", kinds)
	}
	for _, err := range []error{
		uuids(map[string]string{"vendor_id": r.GetVendorId(), "branch_id": r.GetBranchId()}),
		text(maxShort, true, map[string]string{"call_id": r.GetCallId()}),
		text(maxShort, false, map[string]string{"product": r.GetProduct(), "purchase_date": r.GetPurchaseDate()}),
		text(maxLong, false, map[string]string{"issue": r.GetIssue()}),
	} {
		if err != nil {
			return nil, err
		}
	}
	t := store.NewTicket{
		VendorID: r.GetVendorId(), BranchID: r.GetBranchId(), CallID: r.GetCallId(), Kind: r.GetKind(),
		Product: r.GetProduct(), PurchaseDate: r.GetPurchaseDate(), Issue: r.GetIssue(), Priority: r.GetPriority(),
	}
	// A withheld or unusable caller ID must not stop the complaint being saved.
	if number, err := phone.Normalize(r.GetCallerNumber()); err == nil {
		hash, err := phone.Hash(s.HashKey, number)
		if err != nil {
			return nil, toStatus("hash caller", err)
		}
		t.CallerNumber, t.CallerHash = number, hash
	}
	id, number, err := s.Store.CreateTicket(ctx, t)
	if err != nil {
		return nil, toStatus("create ticket", err)
	}
	return &pb.CreateTicketResponse{TicketId: id, Number: number}, nil
}

// GetReviewDirectory returns owners and staff hashes for the fraud rules.
func (s *Server) GetReviewDirectory(ctx context.Context, _ *pb.GetReviewDirectoryRequest) (*pb.GetReviewDirectoryResponse, error) {
	entries, err := s.Store.ReviewDirectory(ctx)
	if err != nil {
		return nil, toStatus("review directory", err)
	}
	out := &pb.GetReviewDirectoryResponse{}
	for _, e := range entries {
		out.Branches = append(out.Branches, &pb.BranchDirectory{
			BranchId: e.BranchID, VendorId: e.VendorID, StaffCallerHashes: e.Staff,
		})
	}
	return out, nil
}

// CreateVendor adds a vendor.
func (s *Server) CreateVendor(ctx context.Context, r *pb.CreateVendorRequest) (*pb.CreateVendorResponse, error) {
	if !langRE.MatchString(r.GetDefaultLang()) {
		return nil, invalid("default_lang must look like en or hi-IN")
	}
	if err := text(maxShort, true, map[string]string{"name": r.GetName()}); err != nil {
		return nil, err
	}
	id := newUUID()
	if err := s.Store.CreateVendor(ctx, id, r.GetName(), r.GetDefaultLang()); err != nil {
		return nil, toStatus("create vendor", err)
	}
	return &pb.CreateVendorResponse{VendorId: id}, nil
}

// CreateBranch adds a branch.
func (s *Server) CreateBranch(ctx context.Context, r *pb.CreateBranchRequest) (*pb.CreateBranchResponse, error) {
	for _, err := range []error{
		uuids(map[string]string{"vendor_id": r.GetVendorId()}),
		text(maxShort, true, map[string]string{"name": r.GetName()}),
		text(maxShort, false, map[string]string{"category": r.GetCategory(), "address": r.GetAddress()}),
	} {
		if err != nil {
			return nil, err
		}
	}
	id, err := s.Store.CreateBranch(ctx, r.GetVendorId(), r.GetName(), r.GetCategory(), r.GetAddress())
	if err != nil {
		return nil, toStatus("create branch", err)
	}
	return &pb.CreateBranchResponse{BranchId: id}, nil
}

// AssignNumber routes a platform number to a branch.
func (s *Server) AssignNumber(ctx context.Context, r *pb.AssignNumberRequest) (*pb.AssignNumberResponse, error) {
	did, err := phone.Normalize(r.GetDid())
	if err != nil {
		return nil, invalid("did is not a phone number")
	}
	if err := uuids(map[string]string{"vendor_id": r.GetVendorId(), "branch_id": r.GetBranchId()}); err != nil {
		return nil, err
	}
	if err := text(maxShort, false, map[string]string{"provider": r.GetProvider()}); err != nil {
		return nil, err
	}
	if err := s.Store.AssignNumber(ctx, r.GetVendorId(), r.GetBranchId(), did, r.GetProvider()); err != nil {
		return nil, toStatus("assign number", err)
	}
	return &pb.AssignNumberResponse{}, nil
}

// AddStaffNumber excludes a vendor's own number from reviews.
func (s *Server) AddStaffNumber(ctx context.Context, r *pb.AddStaffNumberRequest) (*pb.AddStaffNumberResponse, error) {
	if err := uuids(map[string]string{"vendor_id": r.GetVendorId()}); err != nil {
		return nil, err
	}
	hash, err := phone.Hash(s.HashKey, r.GetPhoneNumber())
	if errors.Is(err, phone.ErrInvalid) {
		return nil, invalid("phone_number is not a phone number")
	} else if err != nil {
		return nil, toStatus("hash staff number", err)
	}
	if err := s.Store.AddStaffHash(ctx, r.GetVendorId(), hash); err != nil {
		return nil, toStatus("add staff number", err)
	}
	return &pb.AddStaffNumberResponse{}, nil
}

// CreateFaq adds an FAQ.
func (s *Server) CreateFaq(ctx context.Context, r *pb.CreateFaqRequest) (*pb.CreateFaqResponse, error) {
	if !langRE.MatchString(r.GetLang()) {
		return nil, invalid("lang must look like en or hi-IN")
	}
	if len(r.GetQuestions()) == 0 || len(r.GetQuestions()) > 20 {
		return nil, invalid("give 1 to 20 phrasings of the question")
	}
	if err := uuids(map[string]string{"vendor_id": r.GetVendorId()}); err != nil {
		return nil, err
	}
	for _, q := range r.GetQuestions() {
		if err := text(maxShort, true, map[string]string{"question": q}); err != nil {
			return nil, err
		}
		if len(kb.Words(q)) == 0 {
			return nil, invalid("a question has no meaningful words")
		}
	}
	if err := text(maxLong, true, map[string]string{"answer": r.GetAnswer()}); err != nil {
		return nil, err
	}
	id, err := s.Store.CreateFAQ(ctx, r.GetVendorId(), r.GetLang(), r.GetQuestions(), r.GetAnswer())
	if err != nil {
		return nil, toStatus("create faq", err)
	}
	return &pb.CreateFaqResponse{FaqId: id}, nil
}

// ListTickets returns a vendor's tickets without caller identity.
func (s *Server) ListTickets(ctx context.Context, r *pb.ListTicketsRequest) (*pb.ListTicketsResponse, error) {
	if err := uuids(map[string]string{"vendor_id": r.GetVendorId()}); err != nil {
		return nil, err
	}
	tickets, err := s.Store.Tickets(ctx, r.GetVendorId())
	if err != nil {
		return nil, toStatus("list tickets", err)
	}
	out := &pb.ListTicketsResponse{}
	for _, t := range tickets {
		out.Tickets = append(out.Tickets, &pb.Ticket{
			TicketId: t.ID, Number: t.Number, BranchId: t.BranchID, Kind: t.Kind, Product: t.Product,
			PurchaseDate: t.PurchaseDate, Issue: t.Issue, Priority: t.Priority, Status: t.Status,
			CreatedAtMs: uint64(t.CreatedAt.UnixMilli()),
		})
	}
	return out, nil
}

// UpdateTicketStatus moves a ticket along.
func (s *Server) UpdateTicketStatus(ctx context.Context, r *pb.UpdateTicketStatusRequest) (*pb.UpdateTicketStatusResponse, error) {
	if !slices.Contains(statuses, r.GetStatus()) {
		return nil, invalid("status must be one of %v", statuses)
	}
	if err := uuids(map[string]string{"vendor_id": r.GetVendorId()}); err != nil {
		return nil, err
	}
	if err := s.Store.SetTicketStatus(ctx, r.GetVendorId(), r.GetNumber(), r.GetStatus()); err != nil {
		return nil, toStatus("update ticket", err)
	}
	return &pb.UpdateTicketStatusResponse{}, nil
}
