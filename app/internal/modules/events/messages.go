package events

// All text used by the events module lives here, so wording can be
// changed in one place.

// Messages sent back to API clients.
const (
	MsgEventsFetched = "events fetched successfully"
	MsgEventFetched  = "event fetched successfully"
	MsgEventNotFound = "event not found"
)

// Messages written to the logs.
const (
	LogListEventsRequest = "list events request"
	LogFindEventRequest  = "find event request"
	LogFetchedAllEvents  = "fetched all events"
	LogFetchedEventByID  = "fetched event by id"
	LogInvalidEventID    = "invalid event id"
	LogEventNotFound     = "event not found"
	LogListEventsFailed  = "failed to list events"
	LogFindEventFailed   = "failed to find event"
)
