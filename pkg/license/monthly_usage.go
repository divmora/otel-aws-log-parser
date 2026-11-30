package license

import (
	"context"
	"log/slog"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatch"
	cwtypes "github.com/aws/aws-sdk-go-v2/service/cloudwatch/types"
)

// MonthlyUsageRefreshInterval is how often a container re-reads the account-wide monthly volume.
const MonthlyUsageRefreshInterval = time.Hour

// MetricQueryAPI is the CloudWatch subset used to read the account-wide monthly volume.
type MetricQueryAPI interface {
	GetMetricData(ctx context.Context, params *cloudwatch.GetMetricDataInput, optFns ...func(*cloudwatch.Options)) (*cloudwatch.GetMetricDataOutput, error)
}

// MonthlyBytes returns the last known account-wide volume (uncompressed bytes) for the current month.
func (q *QuotaTracker) MonthlyBytes() int64 {
	if q == nil {
		return 0
	}
	return q.monthlyBytes.Load()
}

// RefreshMonthlyUsage reads the month-to-date sum of BytesProcessed for the environment from the
// central metrics region, where every region's processor reports its volume. The result is cached
// for MonthlyUsageRefreshInterval; failures keep the previous value and never block processing.
func (q *QuotaTracker) RefreshMonthlyUsage(ctx context.Context, api MetricQueryAPI, env string, now time.Time) {
	if q == nil || api == nil {
		return
	}
	now = now.UTC()
	last := q.lastUsageRefresh.Load()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	if last != 0 && now.Sub(time.Unix(last, 0)) < MonthlyUsageRefreshInterval && time.Unix(last, 0).UTC().After(monthStart) {
		return
	}
	q.lastUsageRefresh.Store(now.Unix())

	// One period covering the whole month so far, rounded up to whole hours.
	hours := int32(now.Sub(monthStart)/time.Hour) + 1
	end := monthStart.Add(time.Duration(hours) * time.Hour)

	if ctx == nil {
		ctx = context.Background()
	}
	qctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	out, err := api.GetMetricData(qctx, &cloudwatch.GetMetricDataInput{
		StartTime: aws.Time(monthStart),
		EndTime:   aws.Time(end),
		MetricDataQueries: []cwtypes.MetricDataQuery{{
			Id: aws.String("monthly_bytes"),
			MetricStat: &cwtypes.MetricStat{
				Metric: &cwtypes.Metric{
					Namespace:  aws.String("Divmora/LogProcessor"),
					MetricName: aws.String("BytesProcessed"),
					Dimensions: []cwtypes.Dimension{{Name: aws.String("Environment"), Value: aws.String(env)}},
				},
				Period: aws.Int32(hours * 3600),
				Stat:   aws.String("Sum"),
			},
		}},
	})
	if err != nil {
		slog.Debug("Could not read monthly log volume from CloudWatch", "error", err)
		return
	}
	var total float64
	for _, r := range out.MetricDataResults {
		for _, v := range r.Values {
			total += v
		}
	}
	q.monthlyBytes.Store(int64(total))
}
