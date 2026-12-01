package grpcapi

import "github.com/voicecrm/voicecrm/libs/go/auth"

const reviewsRPC = "/voicecrm.v1.ReviewsService/"

// Policy is who may call what on the reviews gRPC port. Only the call flow may
// add a vote; caller hashes (ListVotes) are for the operator alone.
func Policy() auth.Policy {
	return auth.Policy{
		"admin": {
			reviewsRPC + "GetBranchRating", reviewsRPC + "ListVotes", reviewsRPC + "Recompute",
			reviewsRPC + "GetDailyDigest",
		},
		"orchestrator": {reviewsRPC + "SubmitSignal"},
		"catalog-api":  {reviewsRPC + "GetBranchRatings"},
		"notifier":     {reviewsRPC + "GetDailyDigest"},
	}
}
