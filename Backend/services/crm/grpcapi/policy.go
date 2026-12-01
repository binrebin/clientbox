package grpcapi

import "github.com/voicecrm/voicecrm/libs/go/auth"

const (
	crmRPC     = "/voicecrm.v1.CrmService/"
	adminRPC   = "/voicecrm.v1.CrmAdminService/"
	routingRPC = "/voicecrm.v1.CallRoutingService/"
)

// Policy is who may call what on the CRM's gRPC port. Each caller gets only what
// it uses. "admin" is the operator.
func Policy() auth.Policy {
	return auth.Policy{
		"admin": {
			adminRPC + "CreateVendor", adminRPC + "CreateBranch", adminRPC + "AssignNumber",
			adminRPC + "AddStaffNumber", adminRPC + "CreateFaq", adminRPC + "ListTickets",
			adminRPC + "UpdateTicketStatus", adminRPC + "SetBranchListing", adminRPC + "SetOwnerAccess",
			routingRPC + "AddPoolNumbers", routingRPC + "GetPoolStats",
		},
		"orchestrator": {
			crmRPC + "ResolveNumber", crmRPC + "AnswerFromKnowledgeBase", crmRPC + "CreateTicket",
			routingRPC + "RouteCall", routingRPC + "EndCall",
		},
		"catalog-api": {crmRPC + "ListPublicShops", routingRPC + "ReserveNumber"},
		"reviews":     {crmRPC + "GetReviewDirectory"},
		"notifier": {
			crmRPC + "GetReviewDirectory", crmRPC + "ListTicketAlerts", crmRPC + "AckTicketAlerts",
			crmRPC + "VerifyOwnerSession",
		},
	}
}
