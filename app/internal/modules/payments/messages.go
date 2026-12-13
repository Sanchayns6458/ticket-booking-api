package payments

// All text used by the payments module lives here, so wording can be
// changed in one place.

// Messages sent back to API clients.
const (
	MsgInvalidCardNumber   = "a valid card number is required"
	MsgInvalidCardExpiry   = "card expiry must be a valid month that has not passed"
	MsgInvalidCardCVC      = "cvc must be 3 or 4 digits"
	MsgPaymentDeclined     = "payment was declined"
	MsgProviderUnavailable = "payment provider is unavailable, please try again"
	MsgUnknownProvider     = "unknown payment provider"
)

// declineReasons turns a decline code into words a customer understands.
var declineReasons = map[string]string{
	CodeCardDeclined:      "card declined",
	CodeInsufficientFunds: "insufficient funds",
}
