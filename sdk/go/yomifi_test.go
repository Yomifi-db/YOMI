package yomifi

import "testing"

func TestLevel(t *testing.T) {
	if got := LevelOf([]Leg{{Units: 2, Px: 10}, {Units: 4, Px: 5}, {Units: 9, Px: 1, Out: true}}); got != 40 {
		t.Fatalf("level %v", got)
	}
}

func TestMedian(t *testing.T) {
	if Median3(101, 99, 100) != 100 {
		t.Fatal("median")
	}
}

func TestLot(t *testing.T) {
	if ToLot(1.23456, "0.01") != "1.23" || ToLot(7.9, "1") != "7" {
		t.Fatal("lot")
	}
}

func TestPlan(t *testing.T) {
	s := Story{Legs: []Leg{{S: "A", Px: 10, W: 0.5}, {S: "B", Px: 2, W: 0.5}}, Specs: map[string]*Spec{"A": {Lot: "0.1", Min: 10}, "B": {Lot: "1", Min: 60}}}
	o, _, p := Plan(s, "long", 50, 2)
	if o[0].Amount != "5.0" || o[1].Amount != "25" || len(p) != 1 {
		t.Fatalf("plan %+v %v", o, p)
	}
}
