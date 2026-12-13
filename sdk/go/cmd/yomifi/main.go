// yomifi board | yomifi story <key> | yomifi plan <key> <long|short> <margin> <leverage> | yomifi read
package main

import (
	"fmt"
	"os"
	"strconv"

	yomifi "github.com/Yomifi-db/YOMI/sdk/go"
)

func pct(v *float64) string {
	if v == nil {
		return "   —   "
	}
	return fmt.Sprintf("%+6.2f%%", *v)
}

func main() {
	c := yomifi.New()
	args := os.Args[1:]
	cmd := "board"
	if len(args) > 0 {
		cmd, args = args[0], args[1:]
	}
	arg := func(i int, d string) string {
		if i < len(args) {
			return args[i]
		}
		return d
	}
	switch cmd {
	case "board":
		b, err := c.Board()
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		for _, s := range b.Stories {
			lvl := 0.0
			if s.Level != nil {
				lvl = *s.Level
			}
			fmt.Printf("%-14s %7.2f %s 24h %s 7d\n", s.Name, lvl, pct(s.Ch24), pct(s.Ch7))
		}
	case "story", "plan":
		s, err := c.Story(arg(0, "agents"))
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		if cmd == "story" {
			fmt.Printf("%s  %.3f  %s 24h\n", s.Name, *s.Level, pct(s.Ch24))
			for _, l := range s.Legs {
				fmt.Printf("  %-9s %5.1f%%  %v\n", l.S, l.W*100, l.Px)
			}
			return
		}
		m, _ := strconv.ParseFloat(arg(2, "100"), 64)
		lev, _ := strconv.ParseFloat(arg(3, "2"), 64)
		orders, notional, problems := yomifi.Plan(s, arg(1, "long"), m, lev)
		for _, o := range orders {
			fmt.Printf("  %s %12s %-9s $%.2f\n", o.Side, o.Amount, o.Symbol, o.USD)
		}
		fmt.Printf("  position $%.2f, taker fees $%.2f\n", notional, notional*0.0004)
		for _, p := range problems {
			fmt.Println("  " + p)
		}
	case "read":
		r, err := c.Read()
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		if r.Text != nil {
			fmt.Printf("%s\n  written by %s in %.1f s\n", *r.Text, *r.Model, float64(r.Ms)/1000)
		} else {
			fmt.Println("no model answered:", r.Reason)
		}
	default:
		fmt.Println("yomifi board | story <key> | plan <key> <long|short> <margin> <leverage> | read")
	}
}
