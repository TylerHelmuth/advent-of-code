package main

func main() {}

//package main
//
//import (
//	"fmt"
//	"io"
//	"log"
//	"os"
//	"strings"
//)
//
//func helper(device string, rules map[string][]string) int {
//	outputs := rules[device]
//	if len(outputs) == 1 && outputs[0] == "out" {
//		return 1
//	}
//	count := 0
//	for _, output := range outputs {
//		c := helper(output, rules)
//		count += c
//	}
//	return count
//
//}
//
//func part1(rules map[string][]string) int {
//	youOutputs := rules["you"]
//	count := 0
//	for _, output := range youOutputs {
//		count += helper(output, rules)
//	}
//	return count
//}
//
//type result struct {
//	count              int
//	foundDAC, foundFFT bool
//}
//
//var memo = make(map[string]result)
//
//func helper2(device string, rules map[string][]string, throughDAC, throughFFT bool) (int, bool, bool) {
//	outputs := rules[device]
//	if len(outputs) == 1 && outputs[0] == "out" {
//		return 1, throughDAC, throughFFT
//	}
//
//	m, ok := memo[device]
//	if !ok {
//		count := 0
//		var foundDAC, foundFFT bool
//		for _, output := range outputs {
//			var c int
//			c, foundDAC, foundFFT = helper2(output, rules, throughDAC || device == "dac", throughFFT || device == "fft")
//			if foundDAC && foundFFT {
//				count += c
//			}
//		}
//		memo[device] = result{
//			count:    count,
//			foundDAC: foundDAC,
//			foundFFT: foundFFT,
//		}
//		return count, foundDAC, foundFFT
//	}
//
//	if throughDAC && throughFFT {
//		return m.count, throughDAC, throughFFT
//	}
//
//	return m.count, m.foundDAC, m.foundFFT
//}
//
//func part2(rules map[string][]string) int {
//	youOutputs := rules["svr"]
//	count := 0
//	for _, output := range youOutputs {
//		c, foundDAC, foundFFT := helper2(output, rules, output == "dac", output == "fft")
//		if foundDAC && foundFFT {
//			count += c
//		}
//	}
//	return count
//}
//
//func main() {
//	f, err := os.Open("/Users/tylerhelmuth/Projects/advent-of-code/2025/11/input.txt")
//	if err != nil {
//		log.Fatal(err)
//	}
//	b, err := io.ReadAll(f)
//	if err != nil {
//		log.Fatal(err)
//	}
//	lines := strings.Split(string(b), "\n")
//
//	rules := make(map[string][]string)
//	for _, line := range lines {
//		device := line[0:3]
//		outputs := strings.Split(line[5:], " ")
//		rules[device] = outputs
//	}
//
//	//fmt.Println(fmt.Sprintf("part 1 count of different paths lead from you to out is %d", part1(rules)))
//	fmt.Println(fmt.Sprintf("part 2 count of different paths lead from srv to out and passed through dac and fft is %d", part2(rules)))
//}
