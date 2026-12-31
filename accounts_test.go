package clearbank_test

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/brokeyourbike/clearbank-api-client-go"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	mock "github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

//go:embed testdata/account-success.json
var accountSuccess []byte

//go:embed testdata/accounts-success.json
var accountsSuccess []byte

//go:embed testdata/account-create-success.json
var accountCreateSuccess []byte

//go:embed testdata/account-fetch-virtual-account.json
var accountFetchVirtualAccountSuccess []byte

func TestFetchAccount(t *testing.T) {
	mockHttpClient := clearbank.NewMockHttpClient(t)
	client := clearbank.NewClient("token", nil, clearbank.WithHTTPClient(mockHttpClient))

	resp := &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader(accountSuccess))}
	mockHttpClient.On("Do", mock.AnythingOfType("*http.Request")).Return(resp, nil).Once()

	accountID := uuid.MustParse("a85002e3-0116-4b14-b7fa-427e60f4f6bc")

	got, err := client.FetchAccount(context.TODO(), accountID)
	require.NoError(t, err)
	assert.Equal(t, accountID, got.Account.ID)
	assert.Len(t, got.Account.Balances, 1)
	assert.Len(t, got.Account.Currency, 1)
	require.NotNil(t, got.Account.MinimumBalance)
	assert.Equal(t, "string", got.Account.MinimumBalance.Name)
	assert.Equal(t, "string", got.Account.BBAN)
	assert.Equal(t, "string", got.Account.UPIC)
	assert.Equal(t, "string", got.Account.CUID)
	assert.Len(t, got.HALLinks, 1)
}

func TestFetchAccount_ExtendedFields(t *testing.T) {
	mockHttpClient := clearbank.NewMockHttpClient(t)
	client := clearbank.NewClient("token", nil, clearbank.WithHTTPClient(mockHttpClient))

	body := `{
		"account": {
			"id": "a85002e3-0116-4b14-b7fa-427e60f4f6bc",
			"name": "Operating Account",
			"label": "Acme Ltd",
			"type": "CACC",
			"currency": ["GBP"],
			"balances": [{
				"name": "Current Account",
				"amount": 2310.55,
				"currency": "GBP",
				"status": "VALU",
				"balanceLastUpdatedAt": "2025-04-19T10:02:00.964Z"
			}],
			"minimumBalance": {
				"name": "Current Account",
				"amount": -200,
				"currency": "GBP",
				"status": "VALU"
			},
			"productType": "Segregated",
			"accountSubType": "SafeguardedPooled",
			"legalOwnerType": "Business",
			"relationshipType": "Single",
			"status": "CBRestricted",
			"statusReason": "Other",
			"timestampCreated": "2025-02-19T11:32:10.934Z",
			"timestampModified": null,
			"iban": "GB12CLBK01020312345678",
			"bban": "CLBK01020312345678",
			"upic": "123456",
			"cuid": "654321"
		},
		"halLinks": [{"name": "self", "href": "/v3/Accounts/a85002e3-0116-4b14-b7fa-427e60f4f6bc", "templated": false}]
	}`

	resp := &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewBufferString(body))}
	mockHttpClient.On("Do", mock.AnythingOfType("*http.Request")).Return(resp, nil).Once()

	accountID := uuid.MustParse("a85002e3-0116-4b14-b7fa-427e60f4f6bc")
	got, err := client.FetchAccount(context.TODO(), accountID)
	require.NoError(t, err)

	assert.Equal(t, clearbank.AccountStatusCBRestricted, got.Account.Status)
	assert.Equal(t, "Segregated", got.Account.ProductType)
	assert.Equal(t, "SafeguardedPooled", got.Account.AccountSubType)
	assert.Equal(t, "Business", got.Account.LegalOwnerType)
	assert.Equal(t, "Single", got.Account.RelationshipType)
	assert.Equal(t, "CLBK01020312345678", got.Account.BBAN)
	assert.Equal(t, "123456", got.Account.UPIC)
	assert.Equal(t, "654321", got.Account.CUID)
	require.NotNil(t, got.Account.MinimumBalance)
	assert.Equal(t, -200.0, got.Account.MinimumBalance.Amount)
	assert.Nil(t, got.Account.MinimumBalance.BalanceLastUpdatedAt)
	require.Len(t, got.Account.Balances, 1)
	require.NotNil(t, got.Account.Balances[0].BalanceLastUpdatedAt)
	assert.Equal(t, time.Date(2025, 4, 19, 10, 2, 0, 964000000, time.UTC), got.Account.Balances[0].BalanceLastUpdatedAt.Time)
	require.NotNil(t, got.Account.TimestampCreated)
	assert.Equal(t, time.Date(2025, 2, 19, 11, 32, 10, 934000000, time.UTC), got.Account.TimestampCreated.Time)
	assert.Nil(t, got.Account.TimestampModified)
	require.Len(t, got.HALLinks, 1)
	assert.Equal(t, "self", got.HALLinks[0].Name)
}

func TestFetchAccount_RequestErr(t *testing.T) {
	mockHttpClient := clearbank.NewMockHttpClient(t)
	client := clearbank.NewClient("token", nil, clearbank.WithHTTPClient(mockHttpClient))

	_, err := client.FetchAccount(nil, uuid.New()) //lint:ignore SA1012 testing failure
	require.Error(t, err)
	require.Contains(t, err.Error(), "failed to create request")
}

func TestFetchAccounts(t *testing.T) {
	mockHttpClient := clearbank.NewMockHttpClient(t)
	client := clearbank.NewClient("token", nil, clearbank.WithHTTPClient(mockHttpClient))

	resp := &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader(accountsSuccess))}
	mockHttpClient.On("Do", mock.AnythingOfType("*http.Request")).Return(resp, nil).Once()

	got, err := client.FetchAccounts(context.TODO(), 1, 100)
	require.NoError(t, err)

	require.Len(t, got.Accounts, 1)
	assert.NotNil(t, got.Accounts[0].MinimumBalance)
	assert.Equal(t, "string", got.Accounts[0].BBAN)
	assert.Equal(t, "string", got.Accounts[0].UPIC)
	assert.Equal(t, "string", got.Accounts[0].CUID)
	assert.Len(t, got.HALLinks, 1)
}

func TestFetchAccounts_RequestErr(t *testing.T) {
	mockHttpClient := clearbank.NewMockHttpClient(t)
	client := clearbank.NewClient("token", nil, clearbank.WithHTTPClient(mockHttpClient))

	_, err := client.FetchAccounts(nil, 1, 100) //lint:ignore SA1012 testing failure
	require.Error(t, err)
	require.Contains(t, err.Error(), "failed to create request")
}

func TestCreateAccount(t *testing.T) {
	mockSigner := clearbank.NewMockSigner(t)
	mockHttpClient := clearbank.NewMockHttpClient(t)
	client := clearbank.NewClient("token", mockSigner, clearbank.WithHTTPClient(mockHttpClient))

	ctx := clearbank.RequestIdContext(context.TODO(), "123")
	mockSigner.On("Sign", ctx, mock.Anything).Return([]byte("signed"), nil).Once()

	resp := &http.Response{StatusCode: http.StatusCreated, Body: io.NopCloser(bytes.NewReader(accountCreateSuccess))}
	mockHttpClient.On("Do", mock.AnythingOfType("*http.Request")).Return(resp, nil).Once()

	got, err := client.CreateAccount(ctx, clearbank.CreateAccountPayload{})
	require.NoError(t, err)
	assert.Equal(t, uuid.MustParse("a85002e3-0116-4b14-b7fa-427e60f4f6bc"), got.Account.ID)
}

func TestCreateAccount_RequestErr(t *testing.T) {
	mockHttpClient := clearbank.NewMockHttpClient(t)
	client := clearbank.NewClient("token", nil, clearbank.WithHTTPClient(mockHttpClient))

	_, err := client.CreateAccount(nil, clearbank.CreateAccountPayload{}) //lint:ignore SA1012 testing failure
	require.Error(t, err)
	require.Contains(t, err.Error(), "failed to create request")
}

func TestFetchVirtualAccount(t *testing.T) {
	mockHttpClient := clearbank.NewMockHttpClient(t)
	client := clearbank.NewClient("token", nil, clearbank.WithHTTPClient(mockHttpClient))

	resp := &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader(accountFetchVirtualAccountSuccess))}
	mockHttpClient.On("Do", mock.AnythingOfType("*http.Request")).Return(resp, nil).Once()

	accountID := uuid.MustParse("9cd1ae28-1db1-447c-8775-32e355234e9d")
	virtualAccountID := uuid.MustParse("8c3748d3-48c1-4e20-a092-cf09d3faf58c")

	got, err := client.FetchVirtualAccount(context.TODO(), accountID, virtualAccountID)
	require.NoError(t, err)
	assert.Equal(t, virtualAccountID, got.Account.ID)
	assert.Equal(t, clearbank.VirtualAccountStatusDisabled, got.Account.Status)
	assert.Equal(t, "CLRB1234567", got.Account.BBAN)
	assert.Len(t, got.HALLinks, 3)
}

func TestFetchVirtualAccountsFor(t *testing.T) {
	mockHttpClient := clearbank.NewMockHttpClient(t)
	client := clearbank.NewClient("token", nil, clearbank.WithHTTPClient(mockHttpClient))

	body := `{
		"accounts": [{
			"id": "8c3748d3-48c1-4e20-a092-cf09d3faf58c",
			"name": "JOHN DOE",
			"label": "JOHN DOE",
			"type": "CACC",
			"status": "Enabled",
			"currency": ["GBP"],
			"iban": "GB12CLBK01020312345678",
			"bban": "CLBK01020312345678",
			"upic": "111222",
			"cuid": "333444",
			"externalIdentifier": "ext-va-1"
		}],
		"halLinks": [{"name": "self", "href": "/v2/Accounts/9cd1ae28-1db1-447c-8775-32e355234e9d/Virtual", "templated": false}]
	}`

	resp := &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewBufferString(body))}
	mockHttpClient.On("Do", mock.AnythingOfType("*http.Request")).Return(resp, nil).Once()

	accountID := uuid.MustParse("9cd1ae28-1db1-447c-8775-32e355234e9d")
	got, err := client.FetchVirtualAccountsFor(context.TODO(), accountID, 1, 10)
	require.NoError(t, err)
	require.Len(t, got.Accounts, 1)
	assert.Equal(t, "CLBK01020312345678", got.Accounts[0].BBAN)
	assert.Equal(t, "111222", got.Accounts[0].UPIC)
	assert.Equal(t, "333444", got.Accounts[0].CUID)
	assert.Equal(t, "ext-va-1", got.Accounts[0].ExternalIdentifier)
	require.Len(t, got.HALLinks, 1)
	assert.Equal(t, "self", got.HALLinks[0].Name)
}

func TestCreateAccountPayload_UsageTypes(t *testing.T) {
	payload := clearbank.CreateAccountPayload{
		Name:      "Client Funds",
		SortCode:  "010203",
		UsageType: clearbank.AccountUsageTypeSafeguardedPooled,
	}
	payload.Owner.Name = "Acme Ltd"

	raw, err := json.Marshal(payload)
	require.NoError(t, err)
	assert.Contains(t, string(raw), `"usageType":"SafeguardedPooled"`)
}
