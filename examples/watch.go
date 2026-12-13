//go:build ignore

// Watch the board: print every story whose level moved since the last read, every 15 seconds.
//
//	cd sdk/go && go run ../../examples/watch.go
package main

import (
	"fmt"
	"time"

	yomifi "github.com/Yomifi-db/YOMI/sdk/go"
)

func main() {
	c := yomifi.New()
	last := map[string]float64{}
	for {
		b, err := c.Board()
		if err != nil {
			fmt.Println(err)
		}
		for _, s := range b.Stories {
			if s.Level == nil {
				continue
			}
			if prev, ok := last[s.Key]; !ok || prev != *s.Level {
				fmt.Printf("%s  %-14s %9.3f\n", time.Now().UTC().Format("15:04:05"), s.Name, *s.Level)
			}
			last[s.Key] = *s.Level
		}
		time.Sleep(15 * time.Second)
	}
}
