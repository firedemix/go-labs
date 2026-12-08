
package main
import "fmt"
func averageAge(ages map[string]int) float64 {
	if len(ages) == 0 {
		return 0
	}
	sum := 0
	for _, age := range ages {
		sum += age
	}
	return float64(sum) / float64(len(ages))
}

func main() {
	ages := map[string]int{
		"Анна":   25,
		"Борис":  30,
		"Виктор": 22,
		"Галина": 28,
	}

	fmt.Printf("Средний возраст: %.2f\n", averageAge(ages))
}