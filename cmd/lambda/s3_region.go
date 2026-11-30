package main

import (
	"context"
	"errors"
	"log/slog"
	"sync"

	"github.com/aws/aws-sdk-go-v2/aws"
	awshttp "github.com/aws/aws-sdk-go-v2/aws/transport/http"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// bucketRegionLookupRegion is the endpoint used to discover a bucket's region
// when the event does not carry it. The us-east-1 endpoint answers HeadBucket
// for buckets in any region with the x-amz-bucket-region header (on success or
// on the 301/403 error response).
const bucketRegionLookupRegion = "us-east-1"

// s3ClientResolver hands out an S3 client signed for the bucket's own region.
//
// A single client pinned to the Lambda's region fails for buckets elsewhere:
// Go SDK v2 does not follow S3 region redirects, and when the Lambda runs in an
// opt-in region (e.g. ap-south-2) S3 answers with 400
// IllegalLocationConstraintException instead of a redirect.
type s3ClientResolver struct {
	cfg           aws.Config
	opts          []func(*s3.Options)
	defaultRegion string

	mu            sync.RWMutex
	clients       map[string]*s3.Client
	bucketRegions map[string]string

	// lookup discovers a bucket's region; replaceable in tests.
	lookup func(ctx context.Context, bucket string) (string, error)
}

// opts are applied to every client before the region override (e.g. the
// dual-stack endpoint fallback from pkg/awsendpoint).
func newS3ClientResolver(cfg aws.Config, opts ...func(*s3.Options)) *s3ClientResolver {
	r := &s3ClientResolver{
		cfg:           cfg,
		opts:          opts,
		defaultRegion: cfg.Region,
		clients:       make(map[string]*s3.Client),
		bucketRegions: make(map[string]string),
	}
	r.lookup = r.headBucketRegion
	return r
}

// ClientFor returns a client for the bucket's region and the region chosen.
// hint is the region reported by the S3 event (the bucket's region); when it
// is empty the region is looked up once per bucket and cached. If the lookup
// fails, the Lambda's own region is used.
func (r *s3ClientResolver) ClientFor(ctx context.Context, logger *slog.Logger, bucket, hint string) (*s3.Client, string) {
	region := r.regionFor(ctx, logger, bucket, hint)
	return r.clientForRegion(region), region
}

func (r *s3ClientResolver) regionFor(ctx context.Context, logger *slog.Logger, bucket, hint string) string {
	if hint != "" {
		r.mu.Lock()
		r.bucketRegions[bucket] = hint
		r.mu.Unlock()
		return hint
	}

	r.mu.RLock()
	region, ok := r.bucketRegions[bucket]
	r.mu.RUnlock()
	if ok {
		return region
	}

	region, err := r.lookup(ctx, bucket)
	if err != nil || region == "" {
		if logger != nil {
			logger.Warn("Could not determine S3 bucket region, using the function's region",
				"bucket", bucket, "fallback_region", r.defaultRegion, "error", err)
		}
		// Not cached: a transient failure should not pin the bucket to the wrong region.
		return r.defaultRegion
	}

	r.mu.Lock()
	r.bucketRegions[bucket] = region
	r.mu.Unlock()
	return region
}

func (r *s3ClientResolver) clientForRegion(region string) *s3.Client {
	r.mu.RLock()
	c, ok := r.clients[region]
	r.mu.RUnlock()
	if ok {
		return c
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	if c, ok := r.clients[region]; ok {
		return c
	}
	optFns := append(append([]func(*s3.Options){}, r.opts...), func(o *s3.Options) {
		if region != "" {
			o.Region = region
		}
	})
	c = s3.NewFromConfig(r.cfg, optFns...)
	r.clients[region] = c
	return c
}

// headBucketRegion reads x-amz-bucket-region via HeadBucket on the us-east-1
// endpoint. S3 returns the header even when the call itself fails with 301
// (bucket elsewhere) or 403 (no s3:ListBucket permission).
func (r *s3ClientResolver) headBucketRegion(ctx context.Context, bucket string) (string, error) {
	out, err := r.clientForRegion(bucketRegionLookupRegion).HeadBucket(ctx, &s3.HeadBucketInput{
		Bucket: aws.String(bucket),
	})
	if err == nil {
		if out.BucketRegion != nil && *out.BucketRegion != "" {
			return *out.BucketRegion, nil
		}
		return bucketRegionLookupRegion, nil
	}

	var re *awshttp.ResponseError
	if errors.As(err, &re) && re.Response != nil {
		if region := re.Response.Header.Get("X-Amz-Bucket-Region"); region != "" {
			return region, nil
		}
	}
	return "", err
}
