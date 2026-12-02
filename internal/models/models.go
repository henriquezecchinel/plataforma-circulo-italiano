package models

import (
	"bytes"
	"encoding/json"
	"errors"
	"regexp"
	"strconv"
	"strings"
)

type User struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Username string `json:"username"`
}
type Item struct {
	ID       int64   `json:"id"`
	Name     string  `json:"name"`
	Category string  `json:"category"`
	Unit     string  `json:"unit"`
	Balance  float64 `json:"balance"`
}
type Movement struct {
	ID              int64   `json:"id"`
	Type            string  `json:"type"`
	ItemID          int64   `json:"item_id"`
	ItemName        string  `json:"item_name"`
	Category        string  `json:"category"`
	Quantity        float64 `json:"quantity"`
	Unit            string  `json:"unit"`
	Date            string  `json:"date"`
	Donor           string  `json:"donor"`
	Notes           string  `json:"notes"`
	Purpose         string  `json:"purpose"`
	CampaignID      *int64  `json:"campaign_id"`
	CampaignTitle   string  `json:"campaign_title"`
	ResponsibleName string  `json:"responsible_name"`
	CreatedAt       string  `json:"created_at"`
}
type Volunteer struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	Contact      string `json:"contact"`
	Availability string `json:"availability"`
	Status       string `json:"status"`
}
type Campaign struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	StartDate   string `json:"start_date"`
	EndDate     string `json:"end_date"`
	Location    string `json:"location"`
	Contact     string `json:"contact"`
	NeededItems string `json:"needed_items"`
	Status      string `json:"status"`
}

// PublicCampaign is intentionally distinct. Never serialize private DB rows here.
type PublicCampaign struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	StartDate   string `json:"start_date"`
	EndDate     string `json:"end_date"`
	Location    string `json:"location"`
	Contact     string `json:"contact"`
	NeededItems string `json:"needed_items"`
	Status      string `json:"status"`
}
type Dashboard struct {
	ActiveVolunteers   int        `json:"active_volunteers"`
	PublishedCampaigns int        `json:"published_campaigns"`
	ItemsInStock       int        `json:"items_in_stock"`
	MovementsCount     int        `json:"movements_count"`
	RecentMovements    []Movement `json:"recent_movements"`
}

// Milli decodes decimal JSON directly to an integer, never via float arithmetic.
// Up to three fractional digits, <= 1 billion units per movement; no exponent.
type Milli int64

var decimal = regexp.MustCompile(`^[0-9]{1,10}(\.[0-9]{1,3})?$`)

func (m *Milli) UnmarshalJSON(data []byte) error {
	s := string(bytes.TrimSpace(data))
	if !decimal.MatchString(s) {
		return errors.New("quantidade deve ser positiva e ter até 3 casas decimais")
	}
	parts := strings.SplitN(s, ".", 2)
	whole, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return err
	}
	frac := int64(0)
	if len(parts) == 2 {
		frac, err = strconv.ParseInt(parts[1]+strings.Repeat("0", 3-len(parts[1])), 10, 64)
		if err != nil {
			return err
		}
	}
	n := whole*1000 + frac
	if n <= 0 || n > 1000000000000 {
		return errors.New("quantidade fora do limite (0 a 1 bilhão)")
	}
	*m = Milli(n)
	return nil
}
func (m Milli) MarshalJSON() ([]byte, error) { return json.Marshal(float64(m) / 1000) }
