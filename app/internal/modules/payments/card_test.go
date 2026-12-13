package payments

import (
	"testing"
	"time"
)

func TestValidateCard(t *testing.T) {
	now := time.Date(2026, time.December, 14, 10, 0, 0, 0, time.UTC)

	valid := func() Card {
		return Card{Number: "4242 4242 4242 4242", ExpMonth: 12, ExpYear: 2030, CVC: "123"}
	}

	t.Run("spaces are removed", func(t *testing.T) {
		c := valid()
		if err := ValidateCard(&c, now); err != nil {
			t.Fatalf("err = %v, want nil", err)
		}
		if c.Number != "4242424242424242" {
			t.Errorf("number = %q, want digits only", c.Number)
		}
	})

	cases := []struct {
		name   string
		change func(c *Card)
		want   string // "" means valid
	}{
		{"dashes", func(c *Card) { c.Number = "4242-4242-4242-4242" }, ""},
		{"expires this month", func(c *Card) { c.ExpMonth, c.ExpYear = 12, 2026 }, ""},
		{"four digit cvc", func(c *Card) { c.CVC = "1234" }, ""},
		{"expired last month", func(c *Card) { c.ExpMonth, c.ExpYear = 11, 2026 }, MsgInvalidCardExpiry},
		{"month 13", func(c *Card) { c.ExpMonth = 13 }, MsgInvalidCardExpiry},
		{"month 0", func(c *Card) { c.ExpMonth = 0 }, MsgInvalidCardExpiry},
		{"bad checksum", func(c *Card) { c.Number = "4242424242424241" }, MsgInvalidCardNumber},
		{"too short", func(c *Card) { c.Number = "4242" }, MsgInvalidCardNumber},
		{"letters", func(c *Card) { c.Number = "4242abcd42424242" }, MsgInvalidCardNumber},
		{"empty", func(c *Card) { c.Number = "" }, MsgInvalidCardNumber},
		{"short cvc", func(c *Card) { c.CVC = "12" }, MsgInvalidCardCVC},
		{"long cvc", func(c *Card) { c.CVC = "12345" }, MsgInvalidCardCVC},
		{"letter cvc", func(c *Card) { c.CVC = "abc" }, MsgInvalidCardCVC},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := valid()
			tc.change(&c)

			err := ValidateCard(&c, now)
			if tc.want == "" {
				if err != nil {
					t.Fatalf("err = %v, want nil", err)
				}
				return
			}
			if err == nil || err.Error() != tc.want {
				t.Fatalf("err = %v, want %q", err, tc.want)
			}
		})
	}
}
