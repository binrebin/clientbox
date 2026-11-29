// Package directory supplies the shop owners and staff numbers the fraud rules
// need.
package directory

import (
	"context"
	"time"

	pb "github.com/voicecrm/voicecrm/gen/go/voicecrm/v1"
	"github.com/voicecrm/voicecrm/services/reviews/fraud"
)

// Source returns the current directory. It must return an error rather than a
// partial or empty directory when it cannot tell.
type Source func(context.Context) (fraud.Directory, error)

// Static always returns d.
func Static(d fraud.Directory) Source {
	return func(context.Context) (fraud.Directory, error) { return d, nil }
}

// timeout allows for a slow first connection. Callers can safely retry.
const timeout = 5 * time.Second

// CRM reads the directory from the CRM on each use, so a newly added staff
// number applies at once. Caching can come with materialised ratings.
func CRM(client pb.CrmServiceClient) Source {
	return func(ctx context.Context) (fraud.Directory, error) {
		ctx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()
		res, err := client.GetReviewDirectory(ctx, &pb.GetReviewDirectoryRequest{})
		if err != nil {
			return fraud.Directory{}, err
		}
		d := fraud.Directory{Staff: map[string]map[string]bool{}, Owner: map[string]string{}}
		for _, b := range res.GetBranches() {
			d.Owner[b.GetBranchId()] = b.GetVendorId()
			staff := map[string]bool{}
			for _, h := range b.GetStaffCallerHashes() {
				staff[h] = true
			}
			d.Staff[b.GetBranchId()] = staff
		}
		return d, nil
	}
}
