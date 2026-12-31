package provider

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewProviderAWS_UsEast1AnonClientUsesAnonymousCredentials(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("AWS_ACCESS_KEY_ID", "")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "")
	t.Setenv("AWS_SESSION_TOKEN", "")
	t.Setenv("AWS_PROFILE", "")
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", filepath.Join(tmp, "missing-credentials"))
	t.Setenv("AWS_CONFIG_FILE", filepath.Join(tmp, "missing-config"))
	t.Setenv("AWS_EC2_METADATA_DISABLED", "true")

	pa, err := NewProviderAWS()
	require.NoError(t, err)
	assert.False(t, pa.hasCredentials)

	anonClient, err := pa.getRegionClient("us-east-1", false)
	require.NoError(t, err)

	if credsProvider := anonClient.Options().Credentials; credsProvider != nil {
		creds, err := credsProvider.Retrieve(context.Background())
		require.NoError(t, err, "us-east-1 anonymous client should not attempt credential lookup or IMDS")
		assert.False(t, creds.HasKeys(), "us-east-1 anonymous client should use anonymous credentials")
	}
}

func TestNewProviderAWS_UsEast1SeparatesAuthAndAnonClients(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("AWS_ACCESS_KEY_ID", "AKIAIOSFODNN7EXAMPLE")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY")
	t.Setenv("AWS_SESSION_TOKEN", "")
	t.Setenv("AWS_PROFILE", "")
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", filepath.Join(tmp, "missing-credentials"))
	t.Setenv("AWS_CONFIG_FILE", filepath.Join(tmp, "missing-config"))
	t.Setenv("AWS_EC2_METADATA_DISABLED", "true")

	pa, err := NewProviderAWS()
	require.NoError(t, err)
	assert.True(t, pa.hasCredentials)

	authClient, err := pa.getRegionClient("us-east-1", true)
	require.NoError(t, err)
	require.NotNil(t, authClient.Options().Credentials)
	authCreds, err := authClient.Options().Credentials.Retrieve(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "AKIAIOSFODNN7EXAMPLE", authCreds.AccessKeyID)

	anonClient, err := pa.getRegionClient("us-east-1", false)
	require.NoError(t, err)
	if credsProvider := anonClient.Options().Credentials; credsProvider != nil {
		anonCreds, err := credsProvider.Retrieve(context.Background())
		require.NoError(t, err)
		assert.False(t, anonCreds.HasKeys())
	}
}
