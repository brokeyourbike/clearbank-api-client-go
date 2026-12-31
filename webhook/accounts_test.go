package webhook_test

import (
	"encoding/json"
	"testing"

	"github.com/brokeyourbike/clearbank-api-client-go/webhook"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAccountCreatedPayload(t *testing.T) {
	validate := validator.New(validator.WithRequiredStructEnabled())

	t.Run("with optional legal owner, relationship type, and customers", func(t *testing.T) {
		raw := `{
			"AccountId": "56de3483-a569-42eb-90cc-acf59661356f",
			"AccountName": "JOHN DOE",
			"AccountHolderLabel": "JOHN DOE",
			"AccountIdentifiers": {
				"IBAN": "GB00CUBK11223312345678",
				"BBAN": "CUBK11223312345678"
			},
			"TimestampCreated": "2018-07-19T13:31:30.8789344Z",
			"AccountType": "CurrentAccount",
			"LegalOwnerType": "Personal",
			"RelationshipType": "Single",
			"Customers": [
				{"CustomerId": "b7e2c8a1-4c2d-4e2a-9e8b-2f6e7b1d9c3a"}
			]
		}`

		var p webhook.AccountCreatedPayload
		require.NoError(t, json.Unmarshal([]byte(raw), &p))
		require.NoError(t, validate.Struct(p))

		assert.Equal(t, uuid.MustParse("56de3483-a569-42eb-90cc-acf59661356f"), p.AccountID)
		assert.Equal(t, webhook.AccountTypeCurrent, p.AccountType)
		assert.Equal(t, "Personal", p.LegalOwnerType)
		assert.Equal(t, "Single", p.RelationshipType)
		require.Len(t, p.Customers, 1)
		assert.Equal(t, uuid.MustParse("b7e2c8a1-4c2d-4e2a-9e8b-2f6e7b1d9c3a"), p.Customers[0].CustomerID)
	})

	t.Run("without optional embedded-banking fields", func(t *testing.T) {
		raw := `{
			"AccountId": "56de3483-a569-42eb-90cc-acf59661356f",
			"AccountName": "JOHN DOE",
			"AccountHolderLabel": "JOHN DOE",
			"AccountIdentifiers": {
				"IBAN": "GB00CUBK11223312345678",
				"BBAN": "CUBK11223312345678"
			},
			"TimestampCreated": "2018-07-19T13:31:30.8789344Z",
			"AccountType": "CurrentAccount"
		}`

		var p webhook.AccountCreatedPayload
		require.NoError(t, json.Unmarshal([]byte(raw), &p))
		require.NoError(t, validate.Struct(p))

		assert.Empty(t, p.LegalOwnerType)
		assert.Empty(t, p.RelationshipType)
		assert.Nil(t, p.Customers)
	})
}
