package clearbank_test

import (
	"bytes"
	"context"
	_ "embed"
	"errors"
	"io"
	"net/http"
	"testing"

	"github.com/brokeyourbike/clearbank-api-client-go"
	"github.com/brokeyourbike/clearbank-api-client-go/signature/local"
	"github.com/sirupsen/logrus"
	logrustest "github.com/sirupsen/logrus/hooks/test"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

//go:embed testdata/bad-request.json
var badRequest []byte

func TestTestAuthentication(t *testing.T) {
	mockHttpClient := clearbank.NewMockHttpClient(t)
	client := clearbank.NewClient("token", clearbank.NewMockSigner(t),
		clearbank.WithHTTPClient(mockHttpClient), clearbank.WithBaseURL("https://example.test"))

	ctx := clearbank.RequestIdContext(context.Background(), "123")
	resp := &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}
	mockHttpClient.On("Do", mock.AnythingOfType("*http.Request")).Run(func(args mock.Arguments) {
		req := args.Get(0).(*http.Request)
		assert.Equal(t, http.MethodGet, req.Method)
		assert.Equal(t, "https://example.test/v1/Test", req.URL.String())
		assert.Equal(t, "Bearer token", req.Header.Get("Authorization"))
		assert.Nil(t, req.Body)
		assert.Empty(t, req.Header.Values("DigitalSignature"))
		assert.Empty(t, req.Header.Values("X-Request-Id"))
	}).Return(resp, nil).Once()

	require.NoError(t, client.TestAuthentication(ctx))
}

func TestTestAuthenticationForbidden(t *testing.T) {
	mockHttpClient := clearbank.NewMockHttpClient(t)
	client := clearbank.NewClient("token", clearbank.NewMockSigner(t), clearbank.WithHTTPClient(mockHttpClient))
	resp := &http.Response{StatusCode: http.StatusForbidden, Body: http.NoBody}
	mockHttpClient.On("Do", mock.AnythingOfType("*http.Request")).Return(resp, nil).Once()

	err := client.TestAuthentication(context.Background())
	require.ErrorIs(t, err, clearbank.UnexpectedResponse{Status: http.StatusForbidden})
}

func TestTestAuthenticationInvalidURL(t *testing.T) {
	client := clearbank.NewClient("token", clearbank.NewMockSigner(t),
		clearbank.WithHTTPClient(clearbank.NewMockHttpClient(t)), clearbank.WithBaseURL("://invalid"))

	err := client.TestAuthentication(context.Background())
	require.ErrorContains(t, err, "failed to create request")
}

func TestTest(t *testing.T) {
	mockSigner := clearbank.NewMockSigner(t)
	mockHttpClient := clearbank.NewMockHttpClient(t)

	logger, hook := logrustest.NewNullLogger()
	logger.SetLevel(logrus.DebugLevel)

	client := clearbank.NewClient("token", mockSigner, clearbank.WithHTTPClient(mockHttpClient), clearbank.WithLogger(logger))

	ctx := clearbank.RequestIdContext(context.TODO(), "123")
	mockSigner.On("Sign", ctx, mock.Anything).Return([]byte("signed"), nil).Once()

	resp := &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(nil))}
	mockHttpClient.On("Do", mock.AnythingOfType("*http.Request")).Return(resp, nil).Once()

	assert.NoError(t, client.Test(ctx, "hello!"))

	require.Equal(t, 2, len(hook.Entries))
	require.Contains(t, hook.Entries[0].Data, "http.request.body.content")
	require.Contains(t, hook.Entries[0].Data, "http.request.headers.request_id")
	require.Contains(t, hook.Entries[1].Data, "http.response.status_code")
	require.Contains(t, hook.Entries[1].Data, "http.response.body.content")
	require.Contains(t, hook.Entries[1].Data, "http.response.headers")

	assert.Equal(t, "123", hook.Entries[0].Data["http.request.headers.request_id"])
}

func TestFailedHttpRequest(t *testing.T) {
	mockHttpClient := clearbank.NewMockHttpClient(t)
	client := clearbank.NewClient("token", local.NewNilSigner(), clearbank.WithHTTPClient(mockHttpClient))
	mockHttpClient.On("Do", mock.AnythingOfType("*http.Request")).Return(nil, errors.New("cannot do")).Once()

	assert.Error(t, client.Test(context.TODO(), "hello!"))
}

func TestFailedSign(t *testing.T) {
	mockSigner := clearbank.NewMockSigner(t)
	mockHttpClient := clearbank.NewMockHttpClient(t)

	client := clearbank.NewClient("token", mockSigner, clearbank.WithHTTPClient(mockHttpClient))

	ctx := context.TODO()
	mockSigner.On("Sign", ctx, mock.Anything).Return(nil, errors.New("failed to sign")).Once()

	assert.Error(t, client.Test(ctx, "hello!"))
}

func TestUnexpectedStatus(t *testing.T) {
	mockSigner := clearbank.NewMockSigner(t)
	mockHttpClient := clearbank.NewMockHttpClient(t)

	client := clearbank.NewClient("token", mockSigner, clearbank.WithHTTPClient(mockHttpClient))

	ctx := context.TODO()
	mockSigner.On("Sign", ctx, mock.Anything).Return([]byte("signed"), nil).Once()

	resp := &http.Response{StatusCode: 500, Body: io.NopCloser(bytes.NewReader(nil))}
	mockHttpClient.On("Do", mock.AnythingOfType("*http.Request")).Return(resp, nil).Once()

	err := client.Test(ctx, "hello!")
	require.Error(t, err)
	require.ErrorIs(t, err, clearbank.UnexpectedResponse{Status: 500})
}

func TestBadRequest(t *testing.T) {
	mockSigner := clearbank.NewMockSigner(t)
	mockHttpClient := clearbank.NewMockHttpClient(t)

	client := clearbank.NewClient("token", mockSigner, clearbank.WithHTTPClient(mockHttpClient))

	ctx := context.TODO()
	mockSigner.On("Sign", ctx, mock.Anything).Return([]byte("signed"), nil).Once()

	resp := &http.Response{StatusCode: 400, Body: io.NopCloser(bytes.NewReader(badRequest))}
	mockHttpClient.On("Do", mock.AnythingOfType("*http.Request")).Return(resp, nil).Once()

	err := client.Test(ctx, "hello!")
	require.Error(t, err)

	got, ok := err.(clearbank.ErrResponse)
	require.True(t, ok)
	require.Equal(t, 123, got.Status)
}
