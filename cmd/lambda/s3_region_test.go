package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

func testResolver(t *testing.T, lookup func(context.Context, string) (string, error)) *s3ClientResolver {
	t.Helper()
	r := newS3ClientResolver(aws.Config{Region: "ap-south-2", Credentials: aws.AnonymousCredentials{}})
	if lookup != nil {
		r.lookup = lookup
	}
	return r
}

func TestResolverUsesEventRegionHint(t *testing.T) {
	r := testResolver(t, func(context.Context, string) (string, error) {
		t.Fatal("lookup must not run when the event carries the bucket region")
		return "", nil
	})

	c, region := r.ClientFor(context.Background(), nil, "logs-mumbai", "ap-south-1")
	if region != "ap-south-1" {
		t.Fatalf("region = %q, want ap-south-1", region)
	}
	if got := c.Options().Region; got != "ap-south-1" {
		t.Fatalf("client region = %q, want ap-south-1", got)
	}

	// Same region reuses the same client.
	c2, _ := r.ClientFor(context.Background(), nil, "other-mumbai-bucket", "ap-south-1")
	if c != c2 {
		t.Fatal("expected cached client to be reused for the same region")
	}
}

func TestResolverLooksUpAndCachesWithoutHint(t *testing.T) {
	var calls atomic.Int32
	r := testResolver(t, func(_ context.Context, bucket string) (string, error) {
		calls.Add(1)
		return "eu-west-1", nil
	})

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c, region := r.ClientFor(context.Background(), nil, "logs-ireland", "")
			if region != "eu-west-1" || c.Options().Region != "eu-west-1" {
				t.Errorf("region = %q / client %q, want eu-west-1", region, c.Options().Region)
			}
		}()
	}
	wg.Wait()

	before := calls.Load()
	r.ClientFor(context.Background(), nil, "logs-ireland", "")
	if calls.Load() != before {
		t.Fatal("expected cached bucket region on later calls")
	}
}

func TestResolverFallsBackToFunctionRegionWithoutCaching(t *testing.T) {
	var calls atomic.Int32
	r := testResolver(t, func(context.Context, string) (string, error) {
		calls.Add(1)
		return "", errors.New("boom")
	})

	_, region := r.ClientFor(context.Background(), nil, "unknown", "")
	if region != "ap-south-2" {
		t.Fatalf("region = %q, want fallback ap-south-2", region)
	}
	r.ClientFor(context.Background(), nil, "unknown", "")
	if calls.Load() != 2 {
		t.Fatalf("lookup calls = %d, want 2 (failures must not be cached)", calls.Load())
	}
}

func TestHeadBucketRegionReadsHeader(t *testing.T) {
	tests := []struct {
		name   string
		status int
		header string
		want   string
		err    bool
	}{
		{"redirect from other region", http.StatusMovedPermanently, "ap-south-1", "ap-south-1", false},
		{"forbidden still carries region", http.StatusForbidden, "eu-central-1", "eu-central-1", false},
		{"success", http.StatusOK, "us-east-1", "us-east-1", false},
		{"not found without header", http.StatusNotFound, "", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				if req.Method != http.MethodHead {
					t.Errorf("method = %s, want HEAD", req.Method)
				}
				if tt.header != "" {
					w.Header().Set("X-Amz-Bucket-Region", tt.header)
				}
				w.WriteHeader(tt.status)
			}))
			defer srv.Close()

			r := testResolver(t, nil)
			// Point the lookup client at the fake server.
			r.clients[bucketRegionLookupRegion] = s3.NewFromConfig(r.cfg, func(o *s3.Options) {
				o.Region = bucketRegionLookupRegion
				o.BaseEndpoint = aws.String(srv.URL)
				o.UsePathStyle = true
				o.RetryMaxAttempts = 1
			})

			got, err := r.headBucketRegion(context.Background(), "some-bucket")
			if (err != nil) != tt.err {
				t.Fatalf("err = %v, want error %v", err, tt.err)
			}
			if got != tt.want {
				t.Fatalf("region = %q, want %q", got, tt.want)
			}
		})
	}
}
