package main

import (
	"fmt"
)

// --- 1. struct ---
// Cat struct
type Cat struct {
	Name string
}

// Dog struct
type Dog struct {
	Name string
}

// Bird struct
type Bird struct {
	Name     string
	FlyCount int
}

// --- 2. interface ---
// Animalインターフェース、SpeakとMoveとFeedメソッドを持つ
type Animal interface {
	Speak() string
	Move() string
	Feed(food string) error
}

// --- 3. method ---
// Catメソッド(状態管理しないので値レシーバー)
func (c Cat) Speak() string {
	return "Meow! I'm " + c.Name
}
func (c Cat) Move() string {
	return "walking softly"
}
func (c Cat) Feed(food string) error {
	if food != "fish" {
		return fmt.Errorf("can't eat %s", food)
	} else {
		fmt.Println("Yum!", food, "!")
		return nil
	}
}

// Dogメソッド(状態管理しないので値レシーバー)
func (d Dog) Speak() string {
	return "Woof! I'm " + d.Name
}
func (d Dog) Move() string {
	return "running fast"
}
func (d Dog) Feed(food string) error {
	if food != "meat" {
		return fmt.Errorf("can't eat %s", food)
	} else {
		fmt.Println("Yum!", food, "!")
		return nil
	}
}

// Birdメソッド(FlyCountで状態管理したいのでポインタレシーバー)
// この場合、*BirdがAnimalを実装、Birdは実装していない
func (b *Bird) Speak() string {
	return "Tweet! I'm " + b.Name
}
func (b *Bird) Move() string {
	b.FlyCount++
	return fmt.Sprintf("flying high (%d) times", b.FlyCount)
}
func (b *Bird) Feed(food string) error {
	if food != "seed" {
		return fmt.Errorf("can't eat %s", food)
	} else {
		fmt.Println("Yum!", food, "!")
		return nil
	}
}

// --- 4. Zoo ---
// Zoo struct
type Zoo struct {
	Animals []Animal // Animal型のスライス
}

// Zooメソッド()
// AddAnimal メソッド、Animalを追加
func (z *Zoo) AddAnimal(a Animal) {
	z.Animals = append(z.Animals, a)
}

// FeedAll メソッド、全てのAnimalに餌を与える
func (z *Zoo) FeedAll(food string) []error {
	fmt.Printf("Zoo feeding all animals with %s:\n", food)
	var errs []error
	for _, a := range z.Animals {
		fmt.Println(a.Speak())
		fmt.Println(a.Move())
		if err := a.Feed(food); err != nil {
			errs = append(errs, err)
		}
	}
	return errs
}

// // --- 4.func ----
// // Animalインターフェースを受け取る関数
// func Introduce(a Animal) {
// 	fmt.Println(a.Speak())
// 	fmt.Println(a.Move())
// }

// --- 5. main ---
func main() {
	// c := Cat{"Dora"}
	// d := Dog{"Koron"}
	// b := Bird{"Chun", 0}

	var z Zoo
	z.AddAnimal(Cat{"Dora"})
	z.AddAnimal(Dog{"Koron"})
	z.AddAnimal(&Bird{"Chun", 0}) // Birdはポインタレシーバーなので、ポインタを渡す
	// z.FeedAll("fish")
	// z.FeedAll("meat")
	// z.FeedAll("seed")
	foods := []string{"fish", "meat", "seed"}
	for _, f := range foods {
		err := z.FeedAll(f)
		for _, e := range err {
			fmt.Println("Error:", e)
		}
	}

	// Introduce(c)
	// Introduce(d)
	// Introduce(&b)
	// Introduce(&b)
}
