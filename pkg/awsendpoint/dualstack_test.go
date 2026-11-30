package awsendpoint

import (
	"context"
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatch"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	smithyendpoints "github.com/aws/smithy-go/endpoints"
)

func s3Endpoint(t *testing.T, p s3.EndpointParameters) string {
	t.Helper()
	o := s3.Options{}
	S3Options(nil)(&o)
	ep, err := o.EndpointResolverV2.ResolveEndpoint(context.Background(), p)
	if err != nil {
		t.Fatalf("resolve %+v: %v", p, err)
	}
	return ep.URI.String()
}

func cwEndpoint(t *testing.T, p cloudwatch.EndpointParameters) string {
	t.Helper()
	o := cloudwatch.Options{}
	CloudWatchOptions(nil)(&o)
	ep, err := o.EndpointResolverV2.ResolveEndpoint(context.Background(), p)
	if err != nil {
		t.Fatalf("resolve %+v: %v", p, err)
	}
	return ep.URI.String()
}

func TestS3DualStackEndpoints(t *testing.T) {
	tests := []struct {
		name string
		p    s3.EndpointParameters
		want string
	}{
		{
			name: "commercial region uses dual-stack",
			p:    s3.EndpointParameters{Region: aws.String("us-east-1"), UseDualStack: aws.Bool(true), Bucket: aws.String("logs")},
			want: "https://logs.s3.dualstack.us-east-1.amazonaws.com",
		},
		{
			name: "GovCloud uses dual-stack",
			p:    s3.EndpointParameters{Region: aws.String("us-gov-west-1"), UseDualStack: aws.Bool(true), Bucket: aws.String("logs")},
			want: "https://logs.s3.dualstack.us-gov-west-1.amazonaws.com",
		},
		{
			name: "dual-stack disabled keeps standard endpoint",
			p:    s3.EndpointParameters{Region: aws.String("eu-west-1"), UseDualStack: aws.Bool(false), Bucket: aws.String("logs")},
			want: "https://logs.s3.eu-west-1.amazonaws.com",
		},
		{
			name: "Object Lambda access point (no dual-stack) falls back",
			p:    s3.EndpointParameters{Region: aws.String("us-east-1"), UseDualStack: aws.Bool(true), UseArnRegion: aws.Bool(true), Bucket: aws.String("arn:aws:s3-object-lambda:us-east-1:123456789012:accesspoint/mybanner")},
			want: "https://mybanner-123456789012.s3-object-lambda.us-east-1.amazonaws.com",
		},
		{
			name: "custom endpoint URL falls back",
			p:    s3.EndpointParameters{Region: aws.String("us-east-1"), UseDualStack: aws.Bool(true), Bucket: aws.String("logs"), Endpoint: aws.String("http://localhost:4566"), ForcePathStyle: aws.Bool(true)},
			want: "http://localhost:4566/logs",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := s3Endpoint(t, tt.p); got != tt.want {
				t.Errorf("endpoint = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCloudWatchDualStackEndpoints(t *testing.T) {
	tests := []struct {
		name string
		p    cloudwatch.EndpointParameters
		want string
	}{
		{
			name: "commercial region uses dual-stack",
			p:    cloudwatch.EndpointParameters{Region: aws.String("ap-south-1"), UseDualStack: aws.Bool(true)},
			want: "https://monitoring.ap-south-1.api.aws",
		},
		{
			name: "dual-stack disabled keeps standard endpoint",
			p:    cloudwatch.EndpointParameters{Region: aws.String("ap-south-1"), UseDualStack: aws.Bool(false)},
			want: "https://monitoring.ap-south-1.amazonaws.com",
		},
		{
			name: "custom endpoint URL falls back",
			p:    cloudwatch.EndpointParameters{Region: aws.String("us-east-1"), UseDualStack: aws.Bool(true), Endpoint: aws.String("http://localhost:4566")},
			want: "http://localhost:4566",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := cwEndpoint(t, tt.p); got != tt.want {
				t.Errorf("endpoint = %q, want %q", got, tt.want)
			}
		})
	}
}

type failingS3Resolver struct{ calls int }

func (f *failingS3Resolver) ResolveEndpoint(context.Context, s3.EndpointParameters) (smithyendpoints.Endpoint, error) {
	f.calls++
	return smithyendpoints.Endpoint{}, errors.New("boom")
}

func TestFallbackReturnsOriginalErrorWhenBothFail(t *testing.T) {
	next := &failingS3Resolver{}
	o := s3.Options{EndpointResolverV2: next}
	S3Options(nil)(&o)
	_, err := o.EndpointResolverV2.ResolveEndpoint(context.Background(), s3.EndpointParameters{Region: aws.String("us-east-1"), UseDualStack: aws.Bool(true)})
	if err == nil || err.Error() != "boom" {
		t.Fatalf("err = %v, want boom", err)
	}
	if next.calls != 2 {
		t.Errorf("calls = %d, want 2 (dual-stack then fallback)", next.calls)
	}
}

func TestFallbackNotAttemptedWhenDualStackOff(t *testing.T) {
	next := &failingS3Resolver{}
	o := s3.Options{EndpointResolverV2: next}
	S3Options(nil)(&o)
	if _, err := o.EndpointResolverV2.ResolveEndpoint(context.Background(), s3.EndpointParameters{Region: aws.String("us-east-1")}); err == nil {
		t.Fatal("expected error")
	}
	if next.calls != 1 {
		t.Errorf("calls = %d, want 1", next.calls)
	}
}

func TestDualStackStateFromConfig(t *testing.T) {
	t.Setenv("AWS_REGION", "us-east-1")
	t.Setenv("AWS_ACCESS_KEY_ID", "test")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "test")
	t.Setenv("AWS_CONFIG_FILE", "/nonexistent")
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", "/nonexistent")

	resolve := func(t *testing.T, enabled bool) string {
		t.Helper()
		cfg, err := config.LoadDefaultConfig(context.Background(), config.WithUseDualStackEndpoint(DualStackState(enabled)))
		if err != nil {
			t.Fatal(err)
		}
		var opts s3.Options
		_ = s3.NewFromConfig(cfg, S3Options(nil), func(o *s3.Options) { opts = *o })
		ep, err := opts.EndpointResolverV2.ResolveEndpoint(context.Background(), s3.EndpointParameters{
			Region:       aws.String(opts.Region),
			UseDualStack: aws.Bool(opts.EndpointOptions.UseDualStackEndpoint == aws.DualStackEndpointStateEnabled),
		})
		if err != nil {
			t.Fatal(err)
		}
		return ep.URI.Host
	}

	t.Run("enabled by flag", func(t *testing.T) {
		if got := resolve(t, true); got != "s3.dualstack.us-east-1.amazonaws.com" {
			t.Errorf("host = %q", got)
		}
	})
	t.Run("disabled by default", func(t *testing.T) {
		if got := resolve(t, false); got != "s3.us-east-1.amazonaws.com" {
			t.Errorf("host = %q", got)
		}
	})
	t.Run("AWS_USE_DUALSTACK_ENDPOINT still honoured when flag is off", func(t *testing.T) {
		t.Setenv("AWS_USE_DUALSTACK_ENDPOINT", "true")
		if got := resolve(t, false); got != "s3.dualstack.us-east-1.amazonaws.com" {
			t.Errorf("host = %q", got)
		}
	})
}
