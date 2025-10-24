package logic

import (
	"math/rand"
	"time"
)

type Omikuji struct {
	Name string
	Weight int
}

var omikuji = []Omikuji{
	{"大吉", 10},
	{"吉", 20},
	{"中吉", 30},
	{"小吉", 40},
	{"末吉", 30},
	{"凶", 20},
	{"大凶", 10},
}

func GetOmikuji() string {
	// 乱数の初期化
	rand.Seed(time.Now().UnixNano())

	totalWeight := 0
	for _, o := range omikuji {
		totalWeight += o.Weight
	}

	// 0~totalWeight-1の範囲で乱数を生成
	randNum := rand.Intn(totalWeight)
	current := 0

	var selected Omikuji
	for _, o := range omikuji {
		current += o.Weight
		if randNum < current {
			selected = o
			break
		}
	}
	return selected.Name
}