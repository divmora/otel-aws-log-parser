package license

import "strings"

// ScopeProcessorAccounts is the custom scope dimension listing the AWS accounts the processor
// (the Lambda function) may run in. These accounts are not counted against Limits.MaxAccounts.
const ScopeProcessorAccounts = "processor_accounts"

// GetProcessorAccounts returns the AWS accounts the processor may run in (Scope.Custom["processor_accounts"]).
func GetProcessorAccounts(c *Claims) []string {
	if c == nil || c.Scope == nil || c.Scope.Custom == nil {
		return nil
	}
	return c.Scope.Custom[ScopeProcessorAccounts]
}

func containsAccount(list []string, account string) bool {
	account = strings.TrimSpace(account)
	for _, a := range list {
		if strings.TrimSpace(a) == account {
			return true
		}
	}
	return false
}

// IsProcessorAccountAllowed reports whether the processor may run in the given AWS account.
// When the license lists processor accounts, only those are allowed; otherwise the source
// account list (Scope.Accounts) applies, where an empty list allows any account.
func IsProcessorAccountAllowed(c *Claims, account string) bool {
	if c == nil {
		return false
	}
	if procs := GetProcessorAccounts(c); len(procs) > 0 {
		return containsAccount(procs, account)
	}
	return c.IsAccountAllowed(account)
}

// IsSourceAccountAllowed reports whether logs from srcAccount may be processed. Logs from the
// processor's own account are allowed when it is a listed processor account.
func IsSourceAccountAllowed(c *Claims, srcAccount, callerAccount string) bool {
	if c == nil {
		return false
	}
	if c.IsAccountAllowed(srcAccount) {
		return true
	}
	return srcAccount == callerAccount && containsAccount(GetProcessorAccounts(c), callerAccount)
}

// checkMaxAccounts tracks distinct source accounts (excluding listed processor accounts) and
// reports whether they exceed Limits.MaxAccounts. A zero limit means unlimited.
func checkMaxAccounts(c *Claims, tracker *ResourceTracker, sourceAccounts []string, callerAccount string) (exceeded bool, count int, maxAccounts int) {
	maxAccounts = GetMaxAccounts(c)
	if maxAccounts <= 0 {
		return false, 0, 0
	}
	procs := GetProcessorAccounts(c)
	seen := make(map[string]struct{})
	for _, a := range sourceAccounts {
		a = strings.TrimSpace(a)
		if a == "" || containsAccount(procs, a) {
			continue
		}
		seen[a] = struct{}{}
		if tracker != nil {
			tracker.Track(a)
		}
	}
	count = len(seen)
	if tracker != nil {
		count = tracker.Count()
	}
	return count > maxAccounts, count, maxAccounts
}
