package grpcapi

import (
	"context"
	"strings"

	pb "github.com/voicecrm/voicecrm/gen/go/voicecrm/v1"
	"github.com/voicecrm/voicecrm/services/crm/internal/store"
)

const (
	maxLanguages = 10
	maxAlerts    = 100
)

// SetBranchListing sets a branch's public details.
func (s *Server) SetBranchListing(ctx context.Context, r *pb.SetBranchListingRequest) (*pb.SetBranchListingResponse, error) {
	locality, region := strings.TrimSpace(r.GetLocality()), strings.TrimSpace(r.GetRegion())
	for _, err := range []error{
		uuids(map[string]string{"vendor_id": r.GetVendorId(), "branch_id": r.GetBranchId()}),
		text(maxShort, true, map[string]string{"locality": locality}),
		text(maxShort, false, map[string]string{"region": region}),
	} {
		if err != nil {
			return nil, err
		}
	}
	lat, lng := r.GetLat(), r.GetLng()
	// The negated form also rejects NaN. 0,0 is in the ocean: it means unset.
	if !(lat >= -90 && lat <= 90 && lng >= -180 && lng <= 180) || (lat == 0 && lng == 0) {
		return nil, invalid("lat and lng must be the shop's position")
	}
	if len(r.GetLanguages()) > maxLanguages {
		return nil, invalid("at most %d languages", maxLanguages)
	}
	for _, l := range r.GetLanguages() {
		if !langRE.MatchString(l) {
			return nil, invalid("languages must look like en or hi-IN")
		}
	}
	slug, qr, err := s.Store.SetListing(ctx, r.GetVendorId(), r.GetBranchId(), store.Listing{
		Listed: r.GetListed(), Locality: locality, Region: region, Lat: lat, Lng: lng, Languages: r.GetLanguages(),
	})
	if err != nil {
		return nil, toStatus("set listing", err)
	}
	return &pb.SetBranchListingResponse{Slug: slug, QrCode: qr}, nil
}

// ListPublicShops returns the listed shops.
func (s *Server) ListPublicShops(ctx context.Context, _ *pb.ListPublicShopsRequest) (*pb.ListPublicShopsResponse, error) {
	shops, err := s.Store.PublicShops(ctx)
	if err != nil {
		return nil, toStatus("list public shops", err)
	}
	out := &pb.ListPublicShopsResponse{}
	for _, p := range shops {
		out.Shops = append(out.Shops, &pb.PublicShop{
			BranchId: p.BranchID, Slug: p.Slug, QrCode: p.QRCode, Name: p.Name, Category: p.Category,
			Locality: p.Locality, Region: p.Region, Lat: p.Lat, Lng: p.Lng, Languages: p.Languages,
			Phone: p.Phone, UpdatedAtMs: uint64(p.UpdatedAt.UnixMilli()),
		})
	}
	return out, nil
}

// ListTicketAlerts returns tickets the notifier has not yet taken.
func (s *Server) ListTicketAlerts(ctx context.Context, r *pb.ListTicketAlertsRequest) (*pb.ListTicketAlertsResponse, error) {
	limit := int(r.GetLimit())
	if limit <= 0 || limit > maxAlerts {
		limit = maxAlerts
	}
	alerts, err := s.Store.TicketAlerts(ctx, limit)
	if err != nil {
		return nil, toStatus("list ticket alerts", err)
	}
	out := &pb.ListTicketAlertsResponse{}
	for _, a := range alerts {
		out.Alerts = append(out.Alerts, &pb.TicketAlert{
			Id: uint64(a.ID), VendorId: a.VendorID, BranchId: a.BranchID, TicketId: a.TicketID, Number: a.Number,
			Kind: a.Kind, Product: a.Product, Urgent: a.Urgent,
			CreatedAtMs: uint64(a.CreatedAt.UnixMilli()),
		})
	}
	return out, nil
}

// AckTicketAlerts removes alerts the notifier has stored.
func (s *Server) AckTicketAlerts(ctx context.Context, r *pb.AckTicketAlertsRequest) (*pb.AckTicketAlertsResponse, error) {
	if len(r.GetIds()) > maxAlerts {
		return nil, invalid("at most %d ids", maxAlerts)
	}
	ids := make([]int64, len(r.GetIds()))
	for i, id := range r.GetIds() {
		ids[i] = int64(id)
	}
	if err := s.Store.AckTicketAlerts(ctx, ids); err != nil {
		return nil, toStatus("ack ticket alerts", err)
	}
	return &pb.AckTicketAlertsResponse{}, nil
}
