package logic

import (
	"math/rand"
)

type Description struct {
	Name string
	Description []string
}

func GetDescription(descriptions []Description, name string) string {
	for _, description := range descriptions {
		if description.Name == name {
			return description.Description[rand.Intn(len(description.Description))]
		}
	}
	return "不明な結果です。"
}

func GetOmikujiDescription(name string) string {
	var descriptions = []Description{
		{
			Name: "大吉",
			Description: []string{
				"努力が実を結び、思いがけない幸運が訪れるでしょう。",
				"人間関係が円満に進み、周囲の信頼を得られます。",
				"新しい挑戦を恐れず進めば、大きな成果を得られる時期です。",
			},
		},
		{
			Name: "吉",
			Description: []string{
				"穏やかな日々が続き、心も体も安定しています。",
				"目標に向かって一歩ずつ進めば、確かな成長が感じられるでしょう。",
				"仲間との協力が鍵となる運勢です。支え合いを大切に。",
			},
		},
		{
			Name: "中吉",
			Description: []string{
				"思い通りにいかないこともあるが、最終的には好転します。",
				"タイミングを見極めて行動すれば、良い結果が得られるでしょう。",
				"控えめな姿勢が周囲に好印象を与えます。",
			},
		},
		{
			Name: "小吉",
			Description: []string{
				"小さな幸せが積み重なり、心が満たされる時です。",
				"焦らずじっくり進むことで、思いがけないチャンスを掴めます。",
				"笑顔を忘れずに過ごすと、良縁に恵まれるでしょう。",
			},
		},
		{
			Name: "末吉",
			Description: []string{
				"少し時間はかかるが、努力が報われる兆しがあります。",
				"控えめな行動が幸運を呼び込む鍵となるでしょう。",
				"初心を思い出して、一歩ずつ前へ進みましょう。",
			},
		},
		{
			Name: "凶",
			Description: []string{
				"思い通りにいかない時期ですが、焦らず耐えれば道が開けます。",
				"感情的にならず冷静に判断することが運を呼び戻すポイントです。",
				"無理に動くより、今は静かに力を蓄える時期です。",
			},
		},
		{
			Name: "大凶",
			Description: []string{
				"困難が続くかもしれませんが、学びを得る好機でもあります。",
				"身の回りの整理を行い、気持ちを切り替えると良い方向へ向かいます。",
				"周囲の助けを素直に受け入れることが、再起の鍵になります。",
			},
		},
	}
	return GetDescription(descriptions, name)
}

func GetKoiOmikujiDescription(name string) string {
	var descriptions = []Description{
		{
			Name: "大吉",
			Description: []string{
				"恋の花が満開に咲く予感。思いを伝えれば、きっと届くでしょう。",
				"心を開けば、運命の相手との距離が一気に縮まります。",
				"自然体のあなたが一番魅力的。無理せず、そのままで愛されます。",
			},
		},
		{
			Name: "吉",
			Description: []string{
				"穏やかな恋が続きそう。焦らず育てていくことが大切です。",
				"相手を思いやる気持ちが幸運を引き寄せます。",
				"信頼を深めることで、関係がより確かなものになるでしょう。",
			},
		},
		{
			Name: "中吉",
			Description: []string{
				"恋のチャンスが近づいています。タイミングを逃さないで！",
				"小さな優しさが恋を実らせる鍵となります。",
				"新しい出会いにも目を向けてみると、運命が動き出すかも。",
			},
		},
		{
			Name: "小吉",
			Description: []string{
				"今はゆっくりと絆を深める時。焦らず距離を縮めましょう。",
				"過去の恋にとらわれず、前を向くことで運が開けます。",
				"笑顔を忘れなければ、恋の流れは自然と良い方向に進みます。",
			},
		},
		{
			Name: "末吉",
			Description: []string{
				"少しすれ違いがあるかも。でも誤解は時間が解決してくれます。",
				"恋の進展はゆっくり。信じる気持ちを大切に。",
				"相手を思いやる優しさが、関係を穏やかに保ちます。",
			},
		},
		{
			Name: "凶",
			Description: []string{
				"感情的になりすぎるとトラブルのもと。冷静さを忘れずに。",
				"一人の時間を大切にし、自分の魅力を磨く時です。",
				"無理に進めず、心を整えることで次のチャンスが訪れます。",
			},
		},
		{
			Name: "大凶",
			Description: []string{
				"恋が停滞気味。でもそれは新しい自分に生まれ変わる前触れです。",
				"執着を手放すことで、本当に大切な人に気づけるでしょう。",
				"今は恋よりも心の癒しを優先して。運は必ず回復します。",
			},
		},
	}	
	return GetDescription(descriptions, name)
}