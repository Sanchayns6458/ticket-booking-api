package bookings

import (
	"strings"
	"testing"

	"github.com/Sanchayns6458/ticket-booking-api/internal/modules/payments"
)

func validRequest() CreateBookingRequest {
	phone := ""
	country := " np "
	return CreateBookingRequest{
		Customer: Customer{FullName: " Test User ", Email: "test@example.com", Phone: &phone, Country: &country},
		Items: []ItemRequest{
			{TierID: "0b6f3c1e-5d2a-4f8b-9c01-000000000001", Quantity: 2},
			{TierID: "0b6f3c1e-5d2a-4f8b-9c01-000000000002", Quantity: 1},
		},
		Payment: payments.Card{Number: "4242 4242 4242 4242", ExpMonth: 12, ExpYear: 2030, CVC: "123"},
	}
}

func TestValidateCreateRequest(t *testing.T) {
	t.Run("valid request is cleaned up", func(t *testing.T) {
		req := validRequest()
		if err := validateCreateRequest(&req); err != nil {
			t.Fatalf("err = %v, want nil", err)
		}
		if req.Customer.FullName != "Test User" {
			t.Errorf("full name = %q, want trimmed", req.Customer.FullName)
		}
		if req.Customer.Country == nil || *req.Customer.Country != "NP" {
			t.Errorf("country = %v, want NP", req.Customer.Country)
		}
		if req.Customer.Phone != nil {
			t.Errorf("phone = %q, want nil", *req.Customer.Phone)
		}
	})

	t.Run("tier ids are stored in standard form", func(t *testing.T) {
		req := validRequest()
		req.Items[0].TierID = "urn:uuid:0B6F3C1E-5D2A-4F8B-9C01-000000000001"
		if err := validateCreateRequest(&req); err != nil {
			t.Fatalf("err = %v, want nil", err)
		}
		if req.Items[0].TierID != "0b6f3c1e-5d2a-4f8b-9c01-000000000001" {
			t.Errorf("tier id = %q, want lowercase standard form", req.Items[0].TierID)
		}
	})

	str := func(s string) *string { return &s }

	cases := []struct {
		name   string
		change func(r *CreateBookingRequest)
		want   string
	}{
		{"blank full name", func(r *CreateBookingRequest) { r.Customer.FullName = "   " }, MsgInvalidFullName},
		{"long full name", func(r *CreateBookingRequest) { r.Customer.FullName = strings.Repeat("a", 256) }, MsgInvalidFullName},
		{"bad email", func(r *CreateBookingRequest) { r.Customer.Email = "not-an-email" }, MsgInvalidEmail},
		{"blank email", func(r *CreateBookingRequest) { r.Customer.Email = "" }, MsgInvalidEmail},
		{"long email", func(r *CreateBookingRequest) { r.Customer.Email = strings.Repeat("a", 250) + "@x.com" }, MsgInvalidEmail},
		{"long phone", func(r *CreateBookingRequest) { r.Customer.Phone = str(strings.Repeat("1", 31)) }, MsgInvalidPhone},
		{"country too long", func(r *CreateBookingRequest) { r.Customer.Country = str("NPL") }, MsgInvalidCountry},
		{"country with digits", func(r *CreateBookingRequest) { r.Customer.Country = str("N1") }, MsgInvalidCountry},
		{"no items", func(r *CreateBookingRequest) { r.Items = nil }, MsgInvalidItems},
		{"four items", func(r *CreateBookingRequest) {
			r.Items = []ItemRequest{
				{TierID: "0b6f3c1e-5d2a-4f8b-9c01-000000000001", Quantity: 1},
				{TierID: "0b6f3c1e-5d2a-4f8b-9c01-000000000002", Quantity: 1},
				{TierID: "0b6f3c1e-5d2a-4f8b-9c01-000000000003", Quantity: 1},
				{TierID: "0b6f3c1e-5d2a-4f8b-9c01-000000000004", Quantity: 1},
			}
		}, MsgInvalidItems},
		{"bad tier id", func(r *CreateBookingRequest) { r.Items[0].TierID = "vip" }, MsgInvalidTierID},
		{"zero quantity", func(r *CreateBookingRequest) { r.Items[0].Quantity = 0 }, MsgInvalidQuantity},
		{"eleven tickets", func(r *CreateBookingRequest) { r.Items[0].Quantity = 11 }, MsgInvalidQuantity},
		{"same tier twice", func(r *CreateBookingRequest) { r.Items[1].TierID = r.Items[0].TierID }, MsgDuplicateTier},
		{"missing payment", func(r *CreateBookingRequest) { r.Payment = payments.Card{} }, payments.MsgInvalidCardNumber},
		{"expired card", func(r *CreateBookingRequest) { r.Payment.ExpYear = 2020 }, payments.MsgInvalidCardExpiry},
		{"same tier twice in different case", func(r *CreateBookingRequest) {
			r.Items[0].TierID = "0b6f3c1e-5d2a-4f8b-9c01-00000000000a"
			r.Items[1].TierID = "0B6F3C1E-5D2A-4F8B-9C01-00000000000A"
		}, MsgDuplicateTier},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := validRequest()
			tc.change(&req)

			err := validateCreateRequest(&req)
			if err == nil || err.Error() != tc.want {
				t.Fatalf("err = %v, want %q", err, tc.want)
			}
		})
	}
}
