package main

import "fmt"

func romanToInt(s string) int {
	m := map[string]int{
		"I": 1,
		"V": 5,
		"X": 10,
		"L": 50,
		"C": 100,
		"D": 500,
		"M": 1000,
	}
	ans := 0
	l := len(s)
	for i := 0; i < l; i++ {
		if string(s[i]) == "I" && i+1 < l && string(s[i+1]) == "V" {
			ans += 4
			i++
			continue
		}
		if string(s[i]) == "I" && i+1 < l && string(s[i+1]) == "X" {
			ans += 9
			i++
			continue
		}
		if string(s[i]) == "X" && i+1 < l && string(s[i+1]) == "L" {
			ans += 40
			i++
			continue
		}
		if string(s[i]) == "X" && i+1 < l && string(s[i+1]) == "C" {
			ans += 90
			i++
			continue
		}
		if string(s[i]) == "C" && i+1 < l && string(s[i+1]) == "D" {
			ans += 400
			i++
			continue
		}
		if string(s[i]) == "C" && i+1 < l && string(s[i+1]) == "M" {
			ans += 900
			i++
			continue
		}
		ans += m[string(s[i])]
	}
	return ans
}

func main() {
	fmt.Println(romanToInt("IV"))
}
