package provider

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/sa7mon/s3scanner/bucket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBucketExists301_InactiveAccountReturnsNotExist(t *testing.T) {
	const inactiveXML = `<?xml version="1.0" encoding="UTF-8"?>` +
		`<Error><Code>BucketAccountInactive</Code><Message>The account that owns this bucket is not active.</Message></Error>`

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/animals":
			w.Header().Set("Content-Type", "application/xml")
			w.WriteHeader(http.StatusBadRequest)
			if r.Method == http.MethodGet {
				_, _ = w.Write([]byte(inactiveXML))
			}
		case "/bad-other":
			w.Header().Set("Content-Type", "application/xml")
			w.WriteHeader(http.StatusBadRequest)
			if r.Method == http.MethodGet {
				_, _ = w.Write([]byte(`<Error><Code>InvalidRequest</Code></Error>`))
			}
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client := s3.New(s3.Options{
		Region:       "us-east-1",
		BaseEndpoint: aws.String(srv.URL),
		HTTPClient:   srv.Client(),
		UsePathStyle: true,
	})

	b := bucket.NewBucket("animals")
	exists, region, err := bucketExists301(client, "us-east-1", &b)
	require.NoError(t, err)
	assert.False(t, exists)
	assert.Empty(t, region)

	other := bucket.NewBucket("bad-other")
	exists, _, err = bucketExists301(client, "us-east-1", &other)
	require.Error(t, err)
	assert.False(t, exists)
}
