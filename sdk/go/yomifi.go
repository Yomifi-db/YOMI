// Package yomifi reads Yomifi story indexes from the public API (no key) and carries the index maths the site runs:
// a level is the units each leg holds this week times its price, added up; an order plan splits margin times leverage
// by the live weights and rounds every leg down to its market's lot.
package yomifi

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

// DefaultBase is the API host; YOMIFI_API overrides it.
func DefaultBase() string {
	if v := os.Getenv("YOMIFI_API"); v != "" {
		return v
	}
	return "https://yomifi.fun"
}

type Leg struct {
	S     string   `json:"s"`
	Name  string   `json:"name"`
	Px    float64  `json:"px"`
	Units float64  `json:"units"`
	W     float64  `json:"w"`
	Ch24  *float64 `json:"ch24"`
	Ch7   *float64 `json:"ch7"`
	Out   bool     `json:"out"`
}

type Spec struct {
	Lot    string  `json:"lot"`
	Tick   string  `json:"tick"`
	Min    float64 `json:"min"`
	MaxLev float64 `json:"maxLev"`
}

type Story struct {
	Key       string           `json:"key"`
	Name      string           `json:"name"`
	Line      string           `json:"line"`
	Level     *float64         `json:"level"`
	Ch24      *float64         `json:"ch24"`
	Ch7       *float64         `json:"ch7"`
	NextReset int64            `json:"nextReset"`
	Legs      []Leg            `json:"legs"`
	Specs     map[string]*Spec `json:"specs"`
}

type Board struct {
	At      int64   `json:"at"`
	Base    int64   `json:"base"`
	Stories []Story `json:"stories"`
}

type Read struct {
	Text   *string `json:"text"`
	Model  *string `json:"model"`
	Ms     int64   `json:"ms"`
	Reason string  `json:"reason"`
}

type Band struct {
	Band    float64  `json:"band"`
	USD     *float64 `json:"usd"`
	Binding string   `json:"binding"`
	AtLeast bool     `json:"atLeast"`
}

type Depth struct {
	Key   string `json:"key"`
	Long  []Band `json:"long"`
	Short []Band `json:"short"`
}

type Client struct {
	Base string
	HTTP *http.Client
}

func New() *Client { return &Client{Base: strings.TrimRight(DefaultBase(), "/"), HTTP: &http.Client{Timeout: 20 * time.Second}} }

func (c *Client) get(path string, q url.Values, out any) error {
	u := fmt.Sprintf("%s/api/%s", c.Base, path)
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	req, _ := http.NewRequest("GET", u, nil)
	req.Header.Set("accept", "application/json")
	res, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		var e struct{ Error string }
		_ = json.NewDecoder(res.Body).Decode(&e)
		if e.Error == "" {
			e.Error = res.Status
		}
		return fmt.Errorf("%s", e.Error)
	}
	return json.NewDecoder(res.Body).Decode(out)
}

// Board is every story, live.
func (c *Client) Board() (b Board, err error) { err = c.get("stories", nil, &b); return }

// Story is one story with each leg's order specs.
func (c *Client) Story(key string) (s Story, err error) {
	err = c.get("stories", url.Values{"op": {"story"}, "key": {key}}, &s)
	return
}

// Depth is how much size the story takes within 0.25, 0.5 and 1% on the live books.
func (c *Client) Depth(key string) (d Depth, err error) {
	err = c.get("stories", url.Values{"op": {"depth"}, "key": {key}}, &d)
	return
}

// Read is the engine's two sentence read of the day, written by the connected model.
func (c *Client) Read() (r Read, err error) { err = c.get("read", nil, &r); return }

// LevelOf adds up units times price over the legs that are in this week.
func LevelOf(legs []Leg) float64 {
	t := 0.0
	for _, l := range legs {
		if !l.Out {
			t += l.Units * l.Px
		}
	}
	return t
}

// Median3 is the middle of mark, mid and oracle.
func Median3(a, b, c float64) float64 {
	v := []float64{}
	for _, x := range []float64{a, b, c} {
		if x > 0 {
			v = append(v, x)
		}
	}
	if len(v) == 0 {
		return math.NaN()
	}
	sort.Float64s(v)
	return v[(len(v)-1)/2]
}

// ToLot rounds an amount down to the market's lot, formatted with the lot's decimals.
func ToLot(amount float64, lot string) string {
	step, err := strconv.ParseFloat(lot, 64)
	if err != nil || step <= 0 || amount <= 0 {
		return "0"
	}
	dec := 0
	if i := strings.Index(lot, "."); i >= 0 {
		dec = len(lot) - i - 1
	}
	return strconv.FormatFloat(math.Floor(amount/step+1e-9)*step, 'f', dec, 64)
}

type Order struct {
	Symbol, Side, Amount string
	USD, Price           float64
}

// Plan is the orders a story ticket sends (one side; a pair is two plans with half the margin each).
func Plan(s Story, side string, margin, lev float64) (orders []Order, notional float64, problems []string) {
	for _, l := range s.Legs {
		if l.Out || l.W <= 0 || l.Px <= 0 {
			continue
		}
		lot, min := "0.0001", 0.0
		if sp := s.Specs[l.S]; sp != nil {
			lot, min = sp.Lot, sp.Min
		}
		amt := ToLot(margin*lev*l.W/l.Px, lot)
		a, _ := strconv.ParseFloat(amt, 64)
		real := a * l.Px
		if real < min {
			problems = append(problems, fmt.Sprintf("%s would be $%.2f; the smallest order there is $%.0f", l.S, real, min))
		}
		orders = append(orders, Order{Symbol: l.S, Side: side, Amount: amt, USD: real, Price: l.Px})
		notional += real
	}
	return
}
