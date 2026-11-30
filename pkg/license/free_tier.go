package license

import (
	"fmt"
	"log/slog"
	"strings"
	"time"
)

// Free production tier limits granted by the BSL 1.1 Additional Use Grant.
// Production workloads within these limits need no commercial license key.
const (
	// FreeProdMaxAccounts is the number of AWS accounts covered by the free production tier.
	// Logs must originate from the same AWS account the processor runs in.
	FreeProdMaxAccounts = 1

	// FreeProdMaxResources is the maximum number of active monitored resources
	// (ALBs, NLBs, CloudFront distributions, WAF web ACLs) in the free production tier.
	FreeProdMaxResources = 3

	// FreeProdMaxMonthlyGB is the fair-use monthly volume of uncompressed log data
	// (about 1 GB per day) in the free production tier. Exceeding it only emits warnings.
	FreeProdMaxMonthlyGB = 30

	// FreeProdEntitlementKey groups free production resources in the distributed registry.
	// It is deliberately independent of environment and project names so the limit
	// applies to the whole AWS account.
	FreeProdEntitlementKey = "bsl1.1-free-production"

	// StatusFreeProduction is the status reason for production use within the free tier.
	StatusFreeProduction = "free_production"
)

// FreeProdFeatures lists the features available in the free production tier.
var FreeProdFeatures = []string{
	FeatureParserALB,
	FeatureParserNLB,
	FeatureParserCloudFrontGzip,
	FeatureParserWAF,
	FeatureSenderOTLPHTTP,
	FeatureSecuritySecretsManager,
	FeatureMetricsEMF,
}

// evaluateFreeProductionTier authorizes production use without a license key when the
// workload stays inside the free production tier: one AWS account, up to
// FreeProdMaxResources monitored resources and the FreeProdFeatures set.
// The monthly volume ceiling is soft: exceeding it flags ThroughputExceeded and logs a
// rate-limited warning without blocking. Any other breach needs a commercial license,
// is reported as "unlicensed_production" and blocks in every enforcement mode.
func evaluateFreeProductionTier(opts EnforcementOptions, env, callerAccount, mode string, evalTime time.Time) (*ValidationStatus, error) {
	var violations []string

	// 1. Single AWS account: log sources must match the account the processor runs in.
	for _, src := range opts.SourceAccountIDs {
		src = strings.TrimSpace(src)
		if src == "" {
			continue
		}
		if callerAccount != "" && src != callerAccount {
			violations = append(violations, fmt.Sprintf("logs from AWS account '%s' differ from the processor's account '%s' (free tier covers %d account)", src, callerAccount, FreeProdMaxAccounts))
			break
		}
	}

	// 2. Feature set.
	for _, feat := range opts.ExercisedFeatures {
		feat = strings.TrimSpace(feat)
		if feat == "" || hasFeatureInList(strings.ToLower(feat), FreeProdFeatures) {
			continue
		}
		violations = append(violations, fmt.Sprintf("feature '%s' is not included in the free production tier", feat))
	}

	// 3. Monitored resources, counted across all Lambda containers where a registry is available.
	if opts.ResourceTracker != nil {
		for _, res := range opts.SourceResourceARNs {
			if res != "" {
				opts.ResourceTracker.Track(res)
			}
		}
	}
	activeResources := 0
	if opts.CloudWatchRegistry != nil {
		count, regErr := opts.CloudWatchRegistry.RegisterAndCount(opts.Context, FreeProdEntitlementKey, opts.SourceResourceARNs, evalTime)
		if regErr != nil {
			slog.Warn("Failed to synchronize free production resource registry with CloudWatch",
				"error", regErr,
				"namespace", opts.CloudWatchRegistry.namespace,
				"entitlement_key", FreeProdEntitlementKey,
			)
			if mode == "strict" && IsDeterministicLicenseError(regErr) {
				return &ValidationStatus{
					Valid:        false,
					StatusReason: "registry_error",
					Message:      regErr.Error(),
				}, regErr
			}
		}
		activeResources = count
	}
	// Never count fewer than this container has seen itself, so an unreachable
	// registry (e.g. no route to CloudWatch in the registry region) does not lift the limit.
	localResources := len(opts.SourceResourceARNs)
	if opts.ResourceTracker != nil {
		localResources = opts.ResourceTracker.Count()
	}
	if localResources > activeResources {
		activeResources = localResources
	}
	if activeResources > FreeProdMaxResources {
		violations = append(violations, fmt.Sprintf("active monitored resources (%d) exceed the free production limit (%d)", activeResources, FreeProdMaxResources))
	}

	if len(violations) > 0 {
		msg := fmt.Sprintf("COMMERCIAL LICENSE REQUIRED: Production workload exceeds the BSL 1.1 free production tier (%s). Please obtain a license from licensing@divmora.com or visit https://divmora.com",
			strings.Join(violations, "; "))
		slog.Warn("COMMERCIAL LICENSE REQUIRED",
			"environment", env,
			"caller_account", callerAccount,
			"reasons", violations,
			"contact", "licensing@divmora.com",
		)
		status := &ValidationStatus{
			Valid:         false,
			StatusReason:  "unlicensed_production",
			QuotaExceeded: activeResources > FreeProdMaxResources,
			Message:       msg,
		}
		// Warn mode cannot be used to run beyond the free tier without a key: it only
		// relaxes enforcement for workloads that hold a license (e.g. during renewal).
		if mode != "strict" {
			slog.Warn("DIVMORA_LICENSE_MODE=warn does not apply without a license key; enforcing the free production tier", "mode", mode)
		}
		return status, fmt.Errorf("%s: %w", msg, ErrCommercialLicenseRequired)
	}

	status := &ValidationStatus{
		Valid:        true,
		StatusReason: StatusFreeProduction,
		Message: fmt.Sprintf("Production environment '%s' authorized free of charge under the BSL 1.1 free production tier (%d account, up to %d monitored resources, %d GB/month fair use)",
			env, FreeProdMaxAccounts, FreeProdMaxResources, FreeProdMaxMonthlyGB),
	}

	// 4. Soft monthly volume ceiling.
	if opts.QuotaTracker != nil && opts.QuotaTracker.CheckThroughputQuota(FreeProdMaxMonthlyGB) {
		opts.QuotaTracker.LogFairUseWarningAt(FreeProdMaxMonthlyGB, evalTime)
		status.ThroughputExceeded = true
	}

	return status, nil
}
