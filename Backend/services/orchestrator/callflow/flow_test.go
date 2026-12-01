package callflow

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc"

	pb "github.com/voicecrm/voicecrm/gen/go/voicecrm/v1"
)

type fakes struct {
	pb.CallRoutingServiceClient
	pb.CrmServiceClient
	pb.NluServiceClient
	pb.ReviewsServiceClient
	matched                     bool
	ended                       int
	tickets                     []*pb.CreateTicketRequest
	signals                     []*pb.SubmitSignalRequest
	transcript                  string
	ticketErr, faqErr, nluError error
}

func (f *fakes) RouteCall(context.Context, *pb.RouteCallRequest, ...grpc.CallOption) (*pb.RouteCallResponse, error) {
	return &pb.RouteCallResponse{Matched: f.matched, VendorId: "v", BranchId: "b", CallId: 7, CallerHash: "hash"}, nil
}

func (f *fakes) EndCall(_ context.Context, r *pb.EndCallRequest, _ ...grpc.CallOption) (*pb.EndCallResponse, error) {
	if r.CallId == 7 {
		f.ended++
	}
	return &pb.EndCallResponse{}, nil
}

func (f *fakes) AnswerFromKnowledgeBase(_ context.Context, r *pb.AnswerFromKnowledgeBaseRequest, _ ...grpc.CallOption) (*pb.AnswerFromKnowledgeBaseResponse, error) {
	if strings.Contains(r.Question, "mixer") {
		return &pb.AnswerFromKnowledgeBaseResponse{Found: true, Answer: "2500 rupees."}, f.faqErr
	}
	return &pb.AnswerFromKnowledgeBaseResponse{}, f.faqErr
}

func (f *fakes) CreateTicket(_ context.Context, r *pb.CreateTicketRequest, _ ...grpc.CallOption) (*pb.CreateTicketResponse, error) {
	f.tickets = append(f.tickets, r)
	return &pb.CreateTicketResponse{TicketId: "id", Number: "4071"}, f.ticketErr
}

func (f *fakes) ExtractFeedback(_ context.Context, r *pb.ExtractFeedbackRequest, _ ...grpc.CallOption) (*pb.ExtractFeedbackResponse, error) {
	f.transcript = r.Transcript
	return &pb.ExtractFeedbackResponse{Rating: 4, RatingConfidence: 0.9, RatedBy: "test"}, f.nluError
}

func (f *fakes) SubmitSignal(_ context.Context, r *pb.SubmitSignalRequest, _ ...grpc.CallOption) (*pb.SubmitSignalResponse, error) {
	f.signals = append(f.signals, r)
	return &pb.SubmitSignalResponse{Counted: true}, nil
}

func run(t *testing.T, f *fakes, turns ...string) Result {
	t.Helper()
	flow := &Flow{Routing: f, CRM: f, NLU: f, Reviews: f, Now: time.Now}
	got, err := flow.Run(context.Background(), Call{PoolNumber: "+910000000001", CallerNumber: "9876543210", Turns: turns, Seconds: 40})
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestAnUnlinkedCallDoesNothingElse(t *testing.T) {
	f := &fakes{}
	got := run(t, f, "My mixer is broken")
	if got.Routed || !slices.Equal(got.Said, []string{Rejected}) || len(f.tickets)+len(f.signals)+f.ended != 0 || f.transcript != "" {
		t.Fatal(got, f)
	}
}

func TestAWholeCall(t *testing.T) {
	f := &fakes{matched: true}
	got := run(t, f, "What is the price of a mixer?", "When do you open?", "My fan is broken, it is urgent",
		"It is still not working", "The staff were helpful")
	if !got.Routed || got.Said[0] != Greeting || got.Said[1] != "2500 rupees." || got.Feedback != "counted" || f.ended != 1 {
		t.Fatal(got)
	}
	if len(f.tickets) != 2 || f.tickets[0].Kind != "message" || f.tickets[1].Kind != "complaint" || !f.tickets[1].Priority {
		t.Fatal(f.tickets)
	}
	if !slices.Contains(got.Said, "I have raised complaint ticket 4 0 7 1.") {
		t.Fatal(got.Said)
	}
	s := f.signals[0]
	if s.CallerHash != "hash" || s.BranchId != "b" || s.CallId != got.CallID || s.CallSeconds != 40 || !s.HadSpeech {
		t.Fatal(s)
	}
	// Only the caller's own words are rated.
	if strings.Contains(f.transcript, "recorded") || strings.Contains(f.transcript, "2500") {
		t.Fatalf("transcript %q", f.transcript)
	}
}

func TestFailuresNeverInventAnythingAndFreeTheLine(t *testing.T) {
	f := &fakes{matched: true, ticketErr: errors.New("x"), nluError: errors.New("x")}
	got := run(t, f, "My fan is broken")
	if len(got.Tickets) != 0 || !slices.Contains(got.Said, trouble) || got.Feedback != "failed" || len(f.signals) != 0 || f.ended != 1 {
		t.Fatal(got)
	}
	f = &fakes{matched: true, faqErr: errors.New("x")}
	if got := run(t, f, "What is the price of a mixer?"); slices.Contains(got.Said, "2500 rupees.") || len(f.tickets) != 0 {
		t.Fatal(got)
	}
	if got := run(t, &fakes{matched: true}); got.Feedback != "none" {
		t.Fatal(got)
	}
}

func TestClassify(t *testing.T) {
	for text, want := range map[string]struct {
		intent Intent
		urgent bool
	}{
		"Do you deliver": {Question, false}, "Why is my mixer still broken?": {Complaint, false},
		"The wire is damaged and there is smoke":   {Complaint, true},
		"My heater is broken, my friend was fired": {Complaint, false}, "Nice shop": {Other, false},
	} {
		if intent, urgent := Classify(text); intent != want.intent || urgent != want.urgent {
			t.Errorf("%q: %v %v", text, intent, urgent)
		}
	}
}
