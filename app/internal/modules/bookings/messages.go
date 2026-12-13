package bookings

// All text used by the bookings module lives here, so wording can be
// changed in one place.

// Messages sent back to API clients.
const (
	MsgBookingConfirmed      = "booking confirmed"
	MsgBookingAlreadyExists  = "booking already exists for this request"
	MsgBookingNotCompleted   = "this booking did not go through; use a new Idempotency-Key to try again"
	MsgBookingFetched        = "booking fetched successfully"
	MsgInvalidIdempotencyKey = "Idempotency-Key header must be a UUID"
	MsgInvalidBody           = "request body must be valid JSON"

	MsgBookingNotFound  = "booking not found"
	MsgNotEnoughTickets = "not enough tickets left"
	MsgTierNotFound     = "ticket tier not found"
	MsgMixedEvents      = "all tickets in one booking must be for the same event"
	MsgHoldExpired      = "booking hold expired before payment finished"

	MsgInvalidFullName = "full name is required and must be at most 255 characters"
	MsgInvalidEmail    = "a valid email is required"
	MsgInvalidPhone    = "phone must be at most 30 characters"
	MsgInvalidCountry  = "country must be a 2-letter code such as NP or US"
	MsgInvalidItems    = "choose between 1 and 3 ticket tiers"
	MsgInvalidTierID   = "each item needs a valid tier_id"
	MsgInvalidQuantity = "quantity must be between 1 and 10 per tier"
	MsgDuplicateTier   = "each tier can appear only once"
)

// Messages written to the logs.
const (
	LogCreateBookingRequest = "create booking request"
	LogFindBookingRequest   = "find booking request"
	LogCreateBookingFailed  = "failed to create booking"
	LogFindBookingFailed    = "failed to find booking"
	LogFetchedBookingByID   = "fetched booking by id"
	LogReleasedHold         = "released booking hold"
	LogReleasedExpiredHolds = "released expired booking holds"
	LogReleaseExpiredFailed = "failed to release expired booking holds"
)
