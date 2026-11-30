package license

import (
	"errors"
	"strings"
	"testing"
	"time"
)

// overFreeTierResources holds one more monitored resource than the free production tier allows.
var overFreeTierResources = []string{
	"arn:aws:elasticloadbalancing:us-east-1:123456789012:loadbalancer/app/web-1/1111111111111111",
	"arn:aws:elasticloadbalancing:us-east-1:123456789012:loadbalancer/app/web-2/2222222222222222",
	"arn:aws:elasticloadbalancing:us-east-1:123456789012:loadbalancer/app/web-3/3333333333333333",
	"arn:aws:elasticloadbalancing:us-east-1:123456789012:loadbalancer/app/web-4/4444444444444444",
}

func TestFreeProductionTier_WithinLimits(t *testing.T) {
	for _, mode := range []string{"strict", "auto", "warn"} {
		status, err := Enforce(EnforcementOptions{
			Environment:        "production",
			EnforcementMode:    mode,
			CallerAccountID:    "123456789012",
			SourceAccountIDs:   []string{"123456789012"},
			SourceResourceARNs: overFreeTierResources[:FreeProdMaxResources],
			ResourceTracker:    NewResourceTracker(),
			ExercisedFeatures:  []string{FeatureParserALB, FeatureParserWAF, FeatureParserCloudFrontGzip},
		})
		if err != nil {
			t.Fatalf("mode %s: unexpected error: %v", mode, err)
		}
		if !status.Valid || status.StatusReason != StatusFreeProduction {
			t.Errorf("mode %s: expected valid free_production, got %+v", mode, status)
		}
		if status.ThroughputExceeded {
			t.Errorf("mode %s: unexpected ThroughputExceeded", mode)
		}
	}
}

func TestFreeProductionTier_TooManyResources(t *testing.T) {
	status, err := Enforce(EnforcementOptions{
		Environment:        "production",
		CallerAccountID:    "123456789012",
		SourceResourceARNs: overFreeTierResources,
		ResourceTracker:    NewResourceTracker(),
	})
	if !errors.Is(err, ErrCommercialLicenseRequired) || !IsDeterministicLicenseError(err) {
		t.Fatalf("expected deterministic ErrCommercialLicenseRequired, got %v", err)
	}
	if status.Valid || status.StatusReason != "unlicensed_production" || !status.QuotaExceeded {
		t.Errorf("expected unlicensed_production with QuotaExceeded, got %+v", status)
	}
	if !strings.Contains(status.Message, "free production limit (3)") {
		t.Errorf("message should name the free limit: %s", status.Message)
	}
}

func TestFreeProductionTier_ResourceTrackerAccumulates(t *testing.T) {
	tracker := NewResourceTracker()
	for i, res := range overFreeTierResources {
		status, err := Enforce(EnforcementOptions{
			Environment:        "production",
			EnforcementMode:    "strict",
			CallerAccountID:    "123456789012",
			SourceResourceARNs: []string{res},
			ResourceTracker:    tracker,
		})
		if i < FreeProdMaxResources {
			if err != nil || status.StatusReason != StatusFreeProduction {
				t.Fatalf("invocation %d: expected free_production, got %+v err=%v", i, status, err)
			}
			continue
		}
		if err == nil {
			t.Fatalf("invocation %d: expected the 4th distinct resource to exceed the free tier", i)
		}
	}
}

func TestFreeProductionTier_CrossAccount(t *testing.T) {
	status, err := Enforce(EnforcementOptions{
		Environment:      "production",
		EnforcementMode:  "strict",
		CallerAccountID:  "123456789012",
		SourceAccountIDs: []string{"123456789012", "999988887777"},
	})
	if !errors.Is(err, ErrCommercialLicenseRequired) {
		t.Fatalf("expected ErrCommercialLicenseRequired for cross-account logs, got %v", err)
	}
	if status.Valid || !strings.Contains(status.Message, "999988887777") {
		t.Errorf("expected cross-account violation naming the account, got %+v", status)
	}
}

func TestFreeProductionTier_PaidFeature(t *testing.T) {
	for _, feat := range []string{FeatureParserCloudFrontParquet, FeatureScopeCrossAccount, FeatureEnrichmentUserAgent} {
		_, err := Enforce(EnforcementOptions{
			Environment:       "production",
			EnforcementMode:   "strict",
			CallerAccountID:   "123456789012",
			ExercisedFeatures: []string{FeatureParserALB, feat},
		})
		if !errors.Is(err, ErrCommercialLicenseRequired) {
			t.Errorf("feature %s: expected ErrCommercialLicenseRequired, got %v", feat, err)
		}
	}
}

func TestFreeProductionTier_WarnModeStillBlocksWithoutKey(t *testing.T) {
	status, err := Enforce(EnforcementOptions{
		Environment:        "production",
		EnforcementMode:    "warn",
		CallerAccountID:    "123456789012",
		SourceResourceARNs: overFreeTierResources,
	})
	if !errors.Is(err, ErrCommercialLicenseRequired) {
		t.Fatalf("warn mode must not lift the free tier without a key, got %v", err)
	}
	if status.Valid || status.StatusReason != "unlicensed_production" {
		t.Errorf("expected unlicensed_production status, got %+v", status)
	}
}

func TestFreeProductionTier_MonthlyVolumeIsSoft(t *testing.T) {
	q := NewQuotaTracker()
	q.RecordBytes(int64(FreeProdMaxMonthlyGB)*1_000_000_000 + 1)
	status, err := Enforce(EnforcementOptions{
		Environment:     "production",
		EnforcementMode: "strict",
		CallerAccountID: "123456789012",
		QuotaTracker:    q,
		EvaluationTime:  time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("exceeding the monthly volume must not block, got %v", err)
	}
	if !status.Valid || status.StatusReason != StatusFreeProduction || !status.ThroughputExceeded {
		t.Errorf("expected valid free_production with ThroughputExceeded, got %+v", status)
	}
}

func TestFreeTierRegistryRegion_FixedPerPartition(t *testing.T) {
	cases := map[string]string{
		"ap-south-1":     "us-east-1",
		"eu-west-1":      "us-east-1",
		"us-east-1":      "us-east-1",
		"cn-northwest-1": "cn-north-1",
		"us-gov-east-1":  "us-gov-west-1",
		"us-iso-west-1":  "us-iso-east-1",
		"us-isob-east-1": "us-isob-east-1",
		"eusc-de-east-1": "eusc-de-east-1",
	}
	for region, want := range cases {
		t.Setenv("AWS_REGION", region)
		if got := FreeTierRegistryRegion(); got != want {
			t.Errorf("FreeTierRegistryRegion() in %s = %s, want %s", region, got, want)
		}
		// Without a license key the registry never follows the executing region.
		if got := ResolveRegistryRegion(nil); got != want {
			t.Errorf("ResolveRegistryRegion(nil) in %s = %s, want %s", region, got, want)
		}
	}
}

func TestResolveRegistryRegion_KeyedLicenseUnchanged(t *testing.T) {
	t.Setenv("AWS_REGION", "ap-south-1")
	if got := ResolveRegistryRegion(&Claims{}); got != "ap-south-1" {
		t.Errorf("keyed license without registry metadata should stay regional, got %s", got)
	}
	if got := ResolveRegistryRegion(&Claims{Metadata: map[string]string{"registry_scope": "global", "metrics_region": "eu-west-1"}}); got != "eu-west-1" {
		t.Errorf("global registry should use metrics_region, got %s", got)
	}
}
