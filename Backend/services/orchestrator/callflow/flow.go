// Package callflow is the order of one call, working on text: route it, greet,
// answer or record each thing the caller says, then rate what they said.
//
// Speech is not built: a caller's turn arrives as text and each reply is text.
// Classify is a keyword placeholder for the intent model, and the replies are
// English only. The real media gateway and speech models will drive this flow.
package callflow

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"
	"unicode"

	pb "github.com/voicecrm/voicecrm/gen/go/voicecrm/v1"
)

// Intent is what one turn asks for.
type Intent int

// Intents. Anything else is just heard, and still rated at the end.
const (
	Other Intent = iota
	Question
	Complaint
)

var (
	complaintWords = []string{"complaint", "broken", "not working", "stopped working", "damaged", "defective", "not done"}
	questionStarts = []string{"what ", "when ", "where ", "how ", "do you ", "does ", "is ", "are ", "can "}
	urgentWords    = []string{"urgent", "immediately", "emergency", "shock", "fire", "smoke", "leak", "leaking"}
)

// words lowercases s and keeps whole words, so "fire" does not match "fired".
func words(s string) string {
	fields := strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsMark(r) })
	return " " + strings.Join(fields, " ") + " "
}

func mentions(text string, terms []string) bool {
	w := words(text)
	return slices.ContainsFunc(terms, func(t string) bool { return strings.Contains(w, " "+t+" ") })
}

// Classify is the keyword fake for the intent model. A complaint wins over a
// question, so a complaint phrased as a question still gets a ticket.
func Classify(text string) (intent Intent, urgent bool) {
	if mentions(text, complaintWords) {
		return Complaint, mentions(text, urgentWords)
	}
	t := strings.ToLower(strings.TrimSpace(text))
	if strings.HasSuffix(t, "?") || slices.ContainsFunc(questionStarts, func(p string) bool { return strings.HasPrefix(t, p) }) {
		return Question, false
	}
	return Other, false
}

// Scripts. The greeting is the recording and rating notice of PLAN 8.
const (
	Greeting = "This call is recorded to help the shop serve you. What you like or dislike may count toward " +
		"the shop's public score, and the owner hears your feedback without your name. No recording is ever shown publicly."
	Rejected = "Scan the GloveBox QR code at the shop and call again."
	unknown  = "I do not know that. I have passed your question to the shop."
	heard    = "Thank you. I have noted that."
	trouble  = "I could not save that. Please call again later."
	goodbye  = "Thank you for calling. Goodbye."
)

// Call is one incoming call.
type Call struct {
	PoolNumber   string   `json:"poolNumber"`
	CallerNumber string   `json:"callerNumber"` // empty when withheld
	Lang         string   `json:"lang"`
	Turns        []string `json:"turns"` // what the caller said, in order
	Seconds      uint32   `json:"seconds"`
}

// Ticket is a ticket raised during the call.
type Ticket struct {
	ID     string `json:"id"`
	Number string `json:"number"`
	Kind   string `json:"kind"`
	Urgent bool   `json:"urgent"`
}

// Result is what happened.
type Result struct {
	Routed   bool     `json:"routed"`
	CallID   string   `json:"callId,omitempty"`
	BranchID string   `json:"branchId,omitempty"`
	Said     []string `json:"said"` // what the platform said, in order
	Tickets  []Ticket `json:"tickets,omitempty"`
	// Feedback is "counted", "not counted: <reason>", "none" or "failed". A
	// failure never invents a rating.
	Feedback string `json:"feedback,omitempty"`
}

// Flow reaches the other services.
type Flow struct {
	Routing pb.CallRoutingServiceClient
	CRM     pb.CrmServiceClient
	NLU     pb.NluServiceClient
	Reviews pb.ReviewsServiceClient
	Now     func() time.Time
}

const (
	maxTurns  = 50
	maxTurn   = 2000
	rpcBudget = 20 * time.Second
)

// ErrBadCall means the call description is unusable.
var ErrBadCall = errors.New("callflow: give 0 to 50 turns of at most 2000 characters")

// Run handles one call from routing to hangup.
func (f *Flow) Run(ctx context.Context, c Call) (Result, error) {
	var out Result
	if len(c.Turns) > maxTurns || slices.ContainsFunc(c.Turns, func(t string) bool { return len(t) > maxTurn }) {
		return out, ErrBadCall
	}
	if c.Lang == "" {
		c.Lang = "en"
	}
	started := f.Now()
	route, err := f.Routing.RouteCall(ctx, &pb.RouteCallRequest{PoolNumber: c.PoolNumber, CallerNumber: c.CallerNumber})
	if err != nil {
		return out, fmt.Errorf("route call: %w", err)
	}
	if !route.GetMatched() {
		out.Said = []string{Rejected}
		return out, nil
	}
	// The line is freed however the call ends, even if the request is cancelled.
	defer func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), rpcBudget)
		defer cancel()
		if _, err := f.Routing.EndCall(ctx, &pb.EndCallRequest{PoolNumber: c.PoolNumber, CallId: route.GetCallId()}); err != nil {
			slog.Error("end call", "err", err)
		}
	}()
	out.Routed, out.BranchID = true, route.GetBranchId()
	// Unique across restarts of a rebuilt database, which would repeat route IDs.
	out.CallID = fmt.Sprintf("pool-%d-%d", route.GetCallId(), started.UnixNano())
	out.Said = []string{Greeting}

	raise := func(kind, issue string, urgent bool) {
		if i := slices.IndexFunc(out.Tickets, func(t Ticket) bool { return t.Kind == kind }); i >= 0 {
			// One ticket per call and kind. More detail is not added to it yet.
			out.Said = append(out.Said, "You already have ticket "+spoken(out.Tickets[i].Number)+" for this call.")
			return
		}
		res, err := f.CRM.CreateTicket(ctx, &pb.CreateTicketRequest{
			VendorId: route.GetVendorId(), BranchId: route.GetBranchId(), CallId: out.CallID, Kind: kind,
			Issue: issue, Priority: urgent, CallerNumber: c.CallerNumber,
		})
		if err != nil {
			slog.Error("create ticket", "err", err)
			out.Said = append(out.Said, trouble)
			return
		}
		out.Tickets = append(out.Tickets, Ticket{ID: res.GetTicketId(), Number: res.GetNumber(), Kind: kind, Urgent: urgent})
		if kind == "message" {
			out.Said = append(out.Said, unknown)
		} else {
			out.Said = append(out.Said, "I have raised complaint ticket "+spoken(res.GetNumber())+".")
		}
	}

	for _, turn := range c.Turns {
		if strings.TrimSpace(turn) == "" {
			continue
		}
		switch intent, urgent := Classify(turn); intent {
		case Complaint:
			raise("complaint", turn, urgent)
		case Question:
			answer, err := f.CRM.AnswerFromKnowledgeBase(ctx, &pb.AnswerFromKnowledgeBaseRequest{
				VendorId: route.GetVendorId(), Lang: c.Lang, Question: turn,
			})
			switch {
			case err != nil:
				slog.Error("answer question", "err", err)
				out.Said = append(out.Said, trouble)
			case answer.GetFound():
				out.Said = append(out.Said, answer.GetAnswer()) // word for word
			default:
				raise("message", turn, false)
			}
		default:
			out.Said = append(out.Said, heard)
		}
	}
	out.Said = append(out.Said, goodbye)
	out.Feedback = f.rate(ctx, c, out, route.GetCallerHash(), started)
	return out, nil
}

// spoken reads a ticket number digit by digit.
func spoken(number string) string { return strings.Join(strings.Split(number, ""), " ") }

// rate sends what the caller said to the rater and the result to reviews.
func (f *Flow) rate(ctx context.Context, c Call, r Result, callerHash string, started time.Time) string {
	said := strings.TrimSpace(strings.Join(c.Turns, "\n"))
	if said == "" {
		return "none"
	}
	ctx, cancel := context.WithTimeout(ctx, rpcBudget)
	defer cancel()
	got, err := f.NLU.ExtractFeedback(ctx, &pb.ExtractFeedbackRequest{Transcript: said, Lang: c.Lang})
	if err != nil {
		// The transcript is not kept yet, so this call's feedback is lost.
		slog.Error("rate call", "call", r.CallID, "err", err)
		return "failed"
	}
	res, err := f.Reviews.SubmitSignal(ctx, &pb.SubmitSignalRequest{
		CallId: r.CallID, BranchId: r.BranchID, CallerHash: callerHash, Opinions: got.GetOpinions(),
		Rating: got.GetRating(), RatingConfidence: got.GetRatingConfidence(), RatedBy: got.GetRatedBy(),
		CallSeconds: c.Seconds, HadSpeech: true, AtMs: uint64(started.UnixMilli()),
	})
	switch {
	case err != nil:
		slog.Error("submit rating", "call", r.CallID, "err", err)
		return "failed"
	case res.GetCounted():
		return "counted"
	}
	return "not counted: " + res.GetExcludedReason()
}
