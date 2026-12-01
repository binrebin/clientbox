// Package grpcapi serves voicecrm.v1.ReviewsService.
//
// Callers are authenticated and limited to their methods by libs/go/auth (see
// Policy). Tokens travel in clear text, so it must stay on the private network.
package grpcapi

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/voicecrm/voicecrm/gen/go/voicecrm/v1"
	"github.com/voicecrm/voicecrm/services/reviews/conclusion"
	"github.com/voicecrm/voicecrm/services/reviews/directory"
	"github.com/voicecrm/voicecrm/services/reviews/engine"
	"github.com/voicecrm/voicecrm/services/reviews/fraud"
	"github.com/voicecrm/voicecrm/services/reviews/scoring"
	"github.com/voicecrm/voicecrm/services/reviews/store"
)

// maxClockSkew bounds future timestamps, which would otherwise let one call
// dominate its caller's time-decayed vote.
const maxClockSkew = 5 * time.Minute

// Server evaluates ratings on every read. That is fine for a stub; M4
// materialises branch_ratings.
type Server struct {
	pb.UnimplementedReviewsServiceServer
	Store  store.Store
	Config engine.Config
	// Directory supplies staff numbers and branch owners. If it fails, no rating
	// or conclusion is produced, so staff calls cannot slip through.
	Directory directory.Source
	Now       func() time.Time
	// AllowUnknownBranches accepts calls for branches the directory does not
	// list. Only for trials without a CRM, where the directory is empty.
	AllowUnknownBranches bool
}

// SubmitSignal records one call, keyed by call_id.
func (s *Server) SubmitSignal(ctx context.Context, r *pb.SubmitSignalRequest) (*pb.SubmitSignalResponse, error) {
	sig, err := s.signal(r)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	// Read and check the directory before storing, so a wrong or stale branch ID
	// leaves no vote behind. Nothing is stored if this fails; callers can retry.
	dir, err := s.directory(ctx)
	if err != nil {
		return nil, err
	}
	if _, known := dir.Owner[sig.BranchID]; !known && !s.AllowUnknownBranches {
		return nil, status.Error(codes.NotFound, "branch not found")
	}
	if err := s.Store.Add(ctx, sig); errors.Is(err, store.ErrConflict) {
		return nil, status.Error(codes.AlreadyExists, err.Error())
	} else if err != nil {
		return nil, internal("add signal", err)
	}
	// Excluded calls are stored too, so every exclusion can be audited.
	reason := fraud.Exclude(sig, dir, s.Config.Fraud, s.Config.Scoring)
	return &pb.SubmitSignalResponse{
		Counted: reason == "", ExcludedReason: reason,
		OwnerConclusion: conclusion.Call(sig, dir, s.Config.Scoring),
	}, nil
}

// GetDailyDigest returns one day's anonymous conclusion for the owner.
func (s *Server) GetDailyDigest(ctx context.Context, r *pb.GetDailyDigestRequest) (*pb.GetDailyDigestResponse, error) {
	day, err := time.ParseInLocation(time.DateOnly, r.GetDate(), conclusion.IST)
	if err != nil || r.GetBranchId() == "" {
		return nil, status.Error(codes.InvalidArgument, "branch_id and date (YYYY-MM-DD) are required")
	}
	signals, err := s.Store.All(ctx)
	if err != nil {
		return nil, internal("read signals", err)
	}
	dir, err := s.directory(ctx)
	if err != nil {
		return nil, err
	}
	digest := conclusion.Daily(signals, r.GetBranchId(), day, dir, s.Config.Scoring)
	out := &pb.GetDailyDigestResponse{
		Calls: uint32(digest.Calls), Callers: uint32(digest.Callers), SpokenText: digest.Spoken,
	}
	for _, it := range digest.Items {
		out.Items = append(out.Items, &pb.DigestItem{
			Kind: kindToProto[it.Kind], Aspect: aspectFromName(it.Aspect), Callers: uint32(it.Callers),
		})
	}
	return out, nil
}

const (
	maxOpinions     = 20
	maxDetailRunes  = 80
	maxDigits       = 4 // a longer run of digits may be a phone number
	maxRatedByBytes = 120
)

var kindToProto = map[scoring.Kind]pb.OpinionKind{
	scoring.Liked:      pb.OpinionKind_OPINION_KIND_LIKED,
	scoring.Disliked:   pb.OpinionKind_OPINION_KIND_DISLIKED,
	scoring.Suggestion: pb.OpinionKind_OPINION_KIND_SUGGESTION,
}

func aspectName(a pb.Aspect) string {
	return strings.ToLower(strings.TrimPrefix(a.String(), "ASPECT_"))
}

func aspectFromName(name string) pb.Aspect {
	return pb.Aspect(pb.Aspect_value["ASPECT_"+strings.ToUpper(name)])
}

func opinion(o *pb.Opinion) (scoring.Opinion, error) {
	var kind scoring.Kind
	for k, v := range kindToProto {
		if v == o.GetKind() {
			kind = k
		}
	}
	unit := func(v float32) bool { return v >= 0 && v <= 1 } // false for NaN
	detail := strings.TrimSpace(o.GetDetail())
	_, knownAspect := pb.Aspect_name[int32(o.GetAspect())]
	switch {
	case kind == "":
		return scoring.Opinion{}, errors.New("opinion kind is required")
	case !knownAspect || o.GetAspect() == pb.Aspect_ASPECT_UNSPECIFIED:
		return scoring.Opinion{}, errors.New("opinion aspect is required")
	case !unit(o.GetIntensity()) || !unit(o.GetConfidence()):
		return scoring.Opinion{}, errors.New("intensity and confidence must be 0..1")
	case utf8.RuneCountInString(detail) > maxDetailRunes:
		return scoring.Opinion{}, errors.New("detail is too long")
	case countDigits(detail) > maxDigits:
		return scoring.Opinion{}, errors.New("detail looks like it holds a phone number")
	}
	return scoring.Opinion{
		Kind: kind, Aspect: aspectName(o.GetAspect()), Detail: detail,
		Intensity: float64(o.GetIntensity()), Confidence: float64(o.GetConfidence()),
	}, nil
}

// countDigits counts every digit in any script, so spacing cannot hide a number.
func countDigits(s string) (n int) {
	for _, r := range s {
		if unicode.IsDigit(r) {
			n++
		}
	}
	return n
}

func (s *Server) signal(r *pb.SubmitSignalRequest) (scoring.Signal, error) {
	switch {
	case r.GetCallId() == "" || r.GetBranchId() == "":
		return scoring.Signal{}, errors.New("call_id and branch_id are required")
	case r.GetRating() > 5:
		return scoring.Signal{}, errors.New("rating must be 0..5")
	case !(r.GetRatingConfidence() >= 0 && r.GetRatingConfidence() <= 1): // false for NaN
		return scoring.Signal{}, errors.New("rating_confidence must be 0..1")
	case r.GetRating() > 0 && r.GetRatedBy() == "":
		return scoring.Signal{}, errors.New("rated_by is required with a rating")
	case len(r.GetRatedBy()) > maxRatedByBytes:
		return scoring.Signal{}, errors.New("rated_by is too long")
	case len(r.GetOpinions()) > maxOpinions:
		return scoring.Signal{}, errors.New("too many opinions")
	case r.GetAtMs() == 0 || r.GetAtMs() > uint64(s.Now().Add(maxClockSkew).UnixMilli()):
		return scoring.Signal{}, errors.New("at_ms must be set and not in the future")
	}
	sig := scoring.Signal{
		CallID: r.GetCallId(), BranchID: r.GetBranchId(), CallerHash: r.GetCallerHash(),
		At:          time.UnixMilli(int64(r.GetAtMs())),
		CallSeconds: int(r.GetCallSeconds()), HadSpeech: r.GetHadSpeech(),
		SuspectNumber: r.GetSuspectNumber(),
		Rating:        int(r.GetRating()), RatingConfidence: float64(r.GetRatingConfidence()), RatedBy: r.GetRatedBy(),
	}
	for _, o := range r.GetOpinions() {
		parsed, err := opinion(o)
		if err != nil {
			return scoring.Signal{}, err
		}
		sig.Opinions = append(sig.Opinions, parsed)
	}
	return sig, nil
}

// GetBranchRating returns the public aggregate. A branch with no calls is unrated.
func (s *Server) GetBranchRating(ctx context.Context, r *pb.GetBranchRatingRequest) (*pb.GetBranchRatingResponse, error) {
	res, err := s.evaluate(ctx, r.GetBranchId())
	if err != nil {
		return nil, err
	}
	return toRating(res.Ratings[r.GetBranchId()]), nil
}

// maxBatch bounds one GetBranchRatings request.
const maxBatch = 1000

// GetBranchRatings returns many ratings from one evaluation of the signals.
func (s *Server) GetBranchRatings(ctx context.Context, r *pb.GetBranchRatingsRequest) (*pb.GetBranchRatingsResponse, error) {
	out := &pb.GetBranchRatingsResponse{Ratings: map[string]*pb.GetBranchRatingResponse{}}
	ids := r.GetBranchIds()
	if len(ids) == 0 {
		return out, nil
	}
	if len(ids) > maxBatch || slices.Contains(ids, "") {
		return nil, status.Errorf(codes.InvalidArgument, "give at most %d branch ids", maxBatch)
	}
	res, err := s.evaluate(ctx, ids[0])
	if err != nil {
		return nil, err
	}
	for _, id := range ids {
		out.Ratings[id] = toRating(res.Ratings[id])
	}
	return out, nil
}

// Recompute evaluates a branch afresh. With no cache yet, it equals a read.
func (s *Server) Recompute(ctx context.Context, r *pb.RecomputeRequest) (*pb.RecomputeResponse, error) {
	rating, err := s.GetBranchRating(ctx, &pb.GetBranchRatingRequest{BranchId: r.GetBranchId()})
	if err != nil {
		return nil, err
	}
	return &pb.RecomputeResponse{Rating: rating}, nil
}

// ListVotes returns a branch's votes with their fraud flags, for moderation.
func (s *Server) ListVotes(ctx context.Context, r *pb.ListVotesRequest) (*pb.ListVotesResponse, error) {
	res, err := s.evaluate(ctx, r.GetBranchId())
	if err != nil {
		return nil, err
	}
	out := &pb.ListVotesResponse{}
	for _, v := range res.Votes {
		if v.BranchID != r.GetBranchId() {
			continue
		}
		vote := &pb.Vote{
			CallerHash: v.CallerHash, Value: v.Value, Strength: v.Strength, Trust: v.Trust,
			Calls: uint32(v.Calls), LastCallAtMs: uint64(v.LastCallAt.UnixMilli()),
		}
		for _, f := range res.Flags {
			if f.BranchID == v.BranchID && f.CallerHash == v.CallerHash {
				vote.Flags = append(vote.Flags, f.Rule)
			}
		}
		out.Votes = append(out.Votes, vote)
	}
	return out, nil
}

// evaluate uses all signals, because some fraud rules look across branches.
func (s *Server) evaluate(ctx context.Context, branch string) (engine.Result, error) {
	if branch == "" {
		return engine.Result{}, status.Error(codes.InvalidArgument, "branch_id is required")
	}
	signals, err := s.Store.All(ctx)
	if err != nil {
		return engine.Result{}, internal("read signals", err)
	}
	dir, err := s.directory(ctx)
	if err != nil {
		return engine.Result{}, err
	}
	return engine.Evaluate(engine.Input{Signals: signals, Directory: dir}, s.Config), nil
}

func (s *Server) directory(ctx context.Context) (fraud.Directory, error) {
	dir, err := s.Directory(ctx)
	if err != nil {
		slog.Error("read shop directory", "err", err)
		return fraud.Directory{}, status.Error(codes.Unavailable, "shop directory unavailable, retry later")
	}
	return dir, nil
}

func internal(op string, err error) error {
	slog.Error(op, "err", err)
	return status.Error(codes.Internal, "internal error")
}

func toRating(r scoring.Rating) *pb.GetBranchRatingResponse {
	out := &pb.GetBranchRatingResponse{Votes: uint32(r.Votes), Distribution: r.Distribution[:]}
	if r.Rating != nil {
		v := float32(*r.Rating)
		out.Rating = &v
	}
	return out
}
