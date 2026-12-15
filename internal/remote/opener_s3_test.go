package remote

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	gcaws "gocloud.dev/aws"
)

func TestStripS3BlobParams_ExtractsKnownKeys(t *testing.T) {
	rawURL := "s3://bucket/team-a?region=us-east-1&endpoint=foo&ssetype=aws:kms&kmskeyid=arn&accelerate=true&use_path_style=true&disable_https=true"
	parsed, err := url.Parse(rawURL)
	require.NoError(t, err)

	stripped, options := stripS3BlobParams(parsed.Query())

	assert.Equal(t, "aws:kms", options.encryptionType)
	assert.Equal(t, "arn", options.kmsKeyID)
	assert.True(t, options.accelerate)
	assert.True(t, options.usePathStyle)
	assert.True(t, options.disableHTTPS)

	assert.Equal(t, "us-east-1", stripped.Get("region"))
	assert.Equal(t, "foo", stripped.Get("endpoint"))
	assert.Empty(t, stripped.Get("ssetype"))
	assert.Empty(t, stripped.Get("kmskeyid"))
	assert.Empty(t, stripped.Get("accelerate"))
	assert.Empty(t, stripped.Get("use_path_style"))
	assert.Empty(t, stripped.Get("disable_https"))
}

// TestStripS3BlobParams_BoolKey covers the bool-flag query keys. Each
// row pins one key, asserts only the row-named field flips true, and
// confirms the key is consumed from the residue. The s3ForcePathStyle
// row shares the use_path_style target field on purpose: stripper
// folds the alias into the same field via an OR.
func TestStripS3BlobParams_BoolKey(t *testing.T) {
	type extractor func(s3BlobOptionsFromURL) bool
	tests := map[string]struct {
		key   string
		field extractor
	}{
		"accelerate sets options.accelerate": {
			key:   "accelerate",
			field: func(o s3BlobOptionsFromURL) bool { return o.accelerate },
		},
		"disable_https sets options.disableHTTPS": {
			key:   "disable_https",
			field: func(o s3BlobOptionsFromURL) bool { return o.disableHTTPS },
		},
		"use_path_style sets options.usePathStyle": {
			key:   "use_path_style",
			field: func(o s3BlobOptionsFromURL) bool { return o.usePathStyle },
		},
		"s3ForcePathStyle aliases to options.usePathStyle": {
			key:   "s3ForcePathStyle",
			field: func(o s3BlobOptionsFromURL) bool { return o.usePathStyle },
		},
	}
	for name, testCase := range tests {
		t.Run(name, func(t *testing.T) {
			values := url.Values{}
			values.Set(testCase.key, "true")

			stripped, options := stripS3BlobParams(values)

			assert.True(t, testCase.field(options), "row's field must flip true")
			assert.Empty(t, stripped.Get(testCase.key), "key must be consumed")
		})
	}
}

func TestStripS3BlobParams_OnlyEncryption_PassesAesKeysIntoOptions(t *testing.T) {
	values := url.Values{}
	values.Set("ssetype", "AES256")
	values.Set("kmskeyid", "alias/my-key")

	stripped, options := stripS3BlobParams(values)

	assert.Equal(t, "AES256", options.encryptionType)
	assert.Equal(t, "alias/my-key", options.kmsKeyID)
	assert.Empty(t, stripped.Get("ssetype"))
	assert.Empty(t, stripped.Get("kmskeyid"))
}

func TestStripS3BlobParams_UnknownParams_PassThroughUntouched(t *testing.T) {
	values := url.Values{}
	values.Set("region", "us-east-1")
	values.Set("profile", "archive")
	values.Set("hostname_immutable", "true")

	stripped, options := stripS3BlobParams(values)

	assert.False(t, options.accelerate)
	assert.False(t, options.usePathStyle)
	assert.False(t, options.disableHTTPS)
	assert.Equal(t, "us-east-1", stripped.Get("region"))
	assert.Equal(t, "archive", stripped.Get("profile"))
	assert.Equal(t, "true", stripped.Get("hostname_immutable"))
}

func TestStripS3BlobParams_NonTrueAccelerate_TreatedAsFalse(t *testing.T) {
	values := url.Values{}
	values.Set("accelerate", "yes")

	stripped, options := stripS3BlobParams(values)

	assert.False(t, options.accelerate, "any non-'true' value reads as disabled")
	assert.Empty(t, stripped.Get("accelerate"), "key is still consumed regardless of value")
}

// TestNormalizeEndpointScheme covers each branch of the helper: bare
// host takes https, bare host with disable_https takes http, and an
// already-schemed URL takes the early-return path. Empty endpoint
// lives in its own top-level test because the assertion is different
// (no key inserted, not a value comparison).
func TestNormalizeEndpointScheme(t *testing.T) {
	tests := map[string]struct {
		endpoint     string
		disableHTTPS bool
		want         string
	}{
		"bare host gets https prefix": {
			endpoint: "hel1.your-objectstorage.com",
			want:     "https://hel1.your-objectstorage.com",
		},
		"bare host gets http prefix when disable_https set": {
			endpoint:     "minio.example.test:9000",
			disableHTTPS: true,
			want:         "http://minio.example.test:9000",
		},
		"already-schemed endpoint passes through unchanged": {
			endpoint: "https://hel1.your-objectstorage.com",
			want:     "https://hel1.your-objectstorage.com",
		},
	}
	for name, testCase := range tests {
		t.Run(name, func(t *testing.T) {
			values := url.Values{}
			values.Set("endpoint", testCase.endpoint)

			normalizeEndpointScheme(values, testCase.disableHTTPS)

			assert.Equal(t, testCase.want, values.Get("endpoint"))
		})
	}
}

func TestNormalizeEndpointScheme_EmptyEndpoint_NoKeyInserted(t *testing.T) {
	values := url.Values{}

	normalizeEndpointScheme(values, false)

	_, present := values["endpoint"]
	assert.False(t, present, "must not insert an endpoint key when none was set")
}

func TestS3Opener_AWSConfigFromURL_OverridesCredentialsWhenProvided(t *testing.T) {
	static := credentials.NewStaticCredentialsProvider("test-akid", "test-secret", "")
	opener := newS3Opener(Deps{Credentials: static})

	config, err := opener.awsConfigFromURL(context.Background(), url.Values{
		"region": {"us-east-1"},
	})
	require.NoError(t, err)

	resolved, err := config.Credentials.Retrieve(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "test-akid", resolved.AccessKeyID)
	assert.Equal(t, "test-secret", resolved.SecretAccessKey)
}

func TestS3Opener_AWSConfigFromURL_LeavesGocloudDefaultWhenDepsEmpty(t *testing.T) {
	reference, err := gcaws.V2ConfigFromURLParams(context.Background(), url.Values{
		"region": {"us-east-1"},
	})
	require.NoError(t, err)

	opener := newS3Opener(Deps{})
	actual, err := opener.awsConfigFromURL(context.Background(), url.Values{
		"region": {"us-east-1"},
	})
	require.NoError(t, err)

	// With no override, the helper returns the gocloud-built config
	// untouched. Type equality on Credentials is the strongest stable
	// assertion we can make: a fresh provider instance per call rules
	// out pointer equality, but the provider TYPE matches when no
	// override is applied. The override-set sibling above guarantees
	// that "type matches" rules out the static-credentials override.
	assert.IsType(t, reference.Credentials, actual.Credentials,
		"empty Deps must leave cfg.Credentials at gocloud's default provider")
}

func TestS3Opener_OpenBucketURL_RequestChecksumCalculation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		query        string
		wantChecksum bool
	}{
		{name: "when_required sends no checksum on upload", query: "&request_checksum_calculation=when_required", wantChecksum: false},
		{name: "when_supported sends a checksum on upload", query: "&request_checksum_calculation=when_supported", wantChecksum: true},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var mutex sync.Mutex
			var putHeaders []http.Header
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = io.Copy(io.Discard, r.Body)
				if r.Method == http.MethodPut {
					mutex.Lock()
					putHeaders = append(putHeaders, r.Header.Clone())
					mutex.Unlock()
				}
				w.Header().Set("ETag", `"d41d8cd98f00b204e9800998ecf8427e"`)
				w.WriteHeader(http.StatusOK)
			}))
			t.Cleanup(server.Close)

			endpoint := strings.TrimPrefix(server.URL, "http://")
			bucketURL, err := url.Parse("s3://test-bucket?region=us-east-1&endpoint=" + endpoint +
				"&hostname_immutable=true&use_path_style=true&disable_https=true" + testCase.query)
			require.NoError(t, err)

			opener := newS3Opener(Deps{Credentials: credentials.NewStaticCredentialsProvider("test-akid", "test-secret", "")})
			bucket, err := opener.OpenBucketURL(context.Background(), bucketURL)
			require.NoError(t, err)
			t.Cleanup(func() { require.NoError(t, bucket.Close()) })

			require.NoError(t, bucket.WriteAll(context.Background(), "object.txt", []byte("payload"), nil))

			mutex.Lock()
			defer mutex.Unlock()
			require.Len(t, putHeaders, 1)
			sent := false
			for name := range putHeaders[0] {
				lower := strings.ToLower(name)
				if strings.HasPrefix(lower, "x-amz-checksum-") || lower == "x-amz-sdk-checksum-algorithm" || lower == "x-amz-trailer" {
					sent = true
				}
			}
			assert.Equal(t, testCase.wantChecksum, sent, "headers: %v", putHeaders[0])
		})
	}
}
