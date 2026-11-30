// Package awsendpoint configures AWS SDK clients to prefer dual-stack
// (IPv4 + IPv6) service endpoints where the service supports them.
package awsendpoint

import (
	"context"
	"log/slog"
	"sync"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatch"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	smithyendpoints "github.com/aws/smithy-go/endpoints"
)

// EnvUseDualStack is the environment variable that opts the processor into
// dual-stack endpoints. The standard AWS_USE_DUALSTACK_ENDPOINT variable is
// also honoured by the SDK itself.
const EnvUseDualStack = "USE_DUALSTACK_ENDPOINT"

// DualStackState maps a boolean flag to the SDK's dual-stack endpoint state.
// When disabled it returns DualStackEndpointStateUnset so that the SDK's own
// AWS_USE_DUALSTACK_ENDPOINT / shared-config settings still apply.
func DualStackState(enabled bool) aws.DualStackEndpointState {
	if enabled {
		return aws.DualStackEndpointStateEnabled
	}
	return aws.DualStackEndpointStateUnset
}

// fallbackLogger logs the first fallback per service so operators can see
// that a request went to the IPv4-only endpoint, without logging every call.
type fallbackLogger struct {
	service string
	logger  *slog.Logger
	once    sync.Once
}

func (f *fallbackLogger) log(region string, err error) {
	if f.logger == nil {
		return
	}
	f.once.Do(func() {
		f.logger.Warn("Dual-stack endpoint not available, falling back to IPv4 endpoint",
			"service", f.service, "region", region, "reason", err.Error())
	})
}

type s3Resolver struct {
	next s3.EndpointResolverV2
	fl   *fallbackLogger
}

func (r *s3Resolver) ResolveEndpoint(ctx context.Context, p s3.EndpointParameters) (smithyendpoints.Endpoint, error) {
	ep, err := r.next.ResolveEndpoint(ctx, p)
	if err == nil || !aws.ToBool(p.UseDualStack) {
		return ep, err
	}
	p.UseDualStack = aws.Bool(false)
	fallback, fbErr := r.next.ResolveEndpoint(ctx, p)
	if fbErr != nil {
		return ep, err
	}
	r.fl.log(aws.ToString(p.Region), err)
	return fallback, nil
}

type cloudWatchResolver struct {
	next cloudwatch.EndpointResolverV2
	fl   *fallbackLogger
}

func (r *cloudWatchResolver) ResolveEndpoint(ctx context.Context, p cloudwatch.EndpointParameters) (smithyendpoints.Endpoint, error) {
	ep, err := r.next.ResolveEndpoint(ctx, p)
	if err == nil || !aws.ToBool(p.UseDualStack) {
		return ep, err
	}
	p.UseDualStack = aws.Bool(false)
	fallback, fbErr := r.next.ResolveEndpoint(ctx, p)
	if fbErr != nil {
		return ep, err
	}
	r.fl.log(aws.ToString(p.Region), err)
	return fallback, nil
}

// S3Options returns an S3 client option that resolves the dual-stack endpoint
// when dual-stack is enabled, and falls back to the standard endpoint for any
// request the dual-stack rules reject: a custom endpoint URL (for example
// AWS_ENDPOINT_URL_S3 pointing at LocalStack), S3 Object Lambda, Multi-Region
// Access Points or S3 on Outposts.
func S3Options(logger *slog.Logger) func(*s3.Options) {
	fl := &fallbackLogger{service: "s3", logger: logger}
	return func(o *s3.Options) {
		next := o.EndpointResolverV2
		if next == nil {
			next = s3.NewDefaultEndpointResolverV2()
		}
		o.EndpointResolverV2 = &s3Resolver{next: next, fl: fl}
	}
}

// CloudWatchOptions is the CloudWatch equivalent of S3Options. CloudWatch only
// rejects dual-stack in combination with a custom endpoint URL.
func CloudWatchOptions(logger *slog.Logger) func(*cloudwatch.Options) {
	fl := &fallbackLogger{service: "cloudwatch", logger: logger}
	return func(o *cloudwatch.Options) {
		next := o.EndpointResolverV2
		if next == nil {
			next = cloudwatch.NewDefaultEndpointResolverV2()
		}
		o.EndpointResolverV2 = &cloudWatchResolver{next: next, fl: fl}
	}
}
