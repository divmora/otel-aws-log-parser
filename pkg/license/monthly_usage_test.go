package license

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/cloudwatch"
	cwtypes "github.com/aws/aws-sdk-go-v2/service/cloudwatch/types"
)

type fakeMetricQuery struct {
	calls int
	value float64
	err   error
	last  *cloudwatch.GetMetricDataInput
}

func (f *fakeMetricQuery) GetMetricData(_ context.Context, in *cloudwatch.GetMetricDataInput, _ ...func(*cloudwatch.Options)) (*cloudwatch.GetMetricDataOutput, error) {
	f.calls++
	f.last = in
	if f.err != nil {
		return nil, f.err
	}
	return &cloudwatch.GetMetricDataOutput{MetricDataResults: []cwtypes.MetricDataResult{{Values: []float64{f.value}}}}, nil
}

func TestRefreshMonthlyUsage_AccountWideVolumeTriggersFairUse(t *testing.T) {
	q := NewQuotaTracker()
	api := &fakeMetricQuery{value: 31e9}
	now := time.Date(2026, 12, 10, 15, 30, 0, 0, time.UTC)

	q.RefreshMonthlyUsage(context.Background(), api, "production", now)
	if q.MonthlyBytes() != 31e9 {
		t.Fatalf("MonthlyBytes = %d, want 31e9", q.MonthlyBytes())
	}
	if !q.CheckThroughputQuota(FreeProdMaxMonthlyGB) {
		t.Error("31 GB this month should exceed the 30 GB free allowance")
	}
	if got := *api.last.StartTime; !got.Equal(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("query should start at the beginning of the month, got %s", got)
	}
	if p := *api.last.MetricDataQueries[0].MetricStat.Period; p%3600 != 0 || p < int32(now.Sub(*api.last.StartTime).Seconds()) {
		t.Errorf("period %d should be whole hours covering the month so far", p)
	}
}

func TestRefreshMonthlyUsage_CachedHourlyAndKeepsValueOnError(t *testing.T) {
	q := NewQuotaTracker()
	api := &fakeMetricQuery{value: 5e9}
	now := time.Date(2026, 12, 10, 15, 0, 0, 0, time.UTC)

	q.RefreshMonthlyUsage(context.Background(), api, "production", now)
	q.RefreshMonthlyUsage(context.Background(), api, "production", now.Add(30*time.Minute))
	if api.calls != 1 {
		t.Fatalf("expected one CloudWatch call within the hour, got %d", api.calls)
	}

	api.err = errors.New("throttled")
	q.RefreshMonthlyUsage(context.Background(), api, "production", now.Add(2*time.Hour))
	if q.MonthlyBytes() != 5e9 {
		t.Errorf("a failed refresh should keep the previous value, got %d", q.MonthlyBytes())
	}
}

func TestTrialTier_HasEnterpriseFeatures(t *testing.T) {
	status := &ValidationStatus{Valid: true, Claims: &Claims{Plan: TierTrial}}
	for _, feat := range []string{FeatureParserCloudFrontParquet, FeatureScopeCrossAccount, FeatureEnrichmentUserAgent} {
		if err := AssertFeature(status, "production", feat); err != nil {
			t.Errorf("trial key should include %s, got %v", feat, err)
		}
	}
}
