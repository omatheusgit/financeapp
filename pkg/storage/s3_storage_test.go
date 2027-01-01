package storage

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/mayswind/ezbookkeeping/pkg/settings"
)

// financeapp: with no key in the configuration, the machine's own role signs the requests.
func TestNewS3ObjectStorage_Credentials(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "FROMTHEMACHINE")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "test-only")
	t.Setenv("AWS_SESSION_TOKEN", "")
	t.Setenv("AWS_CONFIG_FILE", "/dev/null")
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", "/dev/null")

	signedBy := ""
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		signedBy = r.Header.Get("Authorization")
	}))
	defer server.Close()

	config := &settings.S3Config{
		Endpoint:     strings.TrimPrefix(server.URL, "http://"),
		Region:       "us-east-1",
		UsePathStyle: true,
		Bucket:       "bucket",
	}

	_, err := NewS3ObjectStorage(&settings.Config{S3Config: config}, "avatar")
	require.NoError(t, err)
	require.Contains(t, signedBy, "Credential=FROMTHEMACHINE/")

	config.AccessKeyID = "FROMTHECONFIG"
	config.SecretAccessKey = "test-only"

	_, err = NewS3ObjectStorage(&settings.Config{S3Config: config}, "avatar")
	require.NoError(t, err)
	require.Contains(t, signedBy, "Credential=FROMTHECONFIG/")
}
