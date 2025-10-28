/*
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("Как тебя зовут?")
	reader := bufio.NewReader(os.Stdin)
	name, _ := reader.ReadString('\n')
	name = strings.TrimSpace(name)
	fmt.Println("Привет,", name)

	fmt.Println("Скажи мне свой возраст, а я посчитаю, сколько тебе будет через 5 лет")
	ageStr, _ := reader.ReadString('\n')
	ageStr = strings.TrimSpace(ageStr)

	age, _ := strconv.Atoi(ageStr)
	results := age + 5
	fmt.Println("Через 5 лет тебе будет", results)
}


package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {

	fmt.Println("Введи расстояние в километрах")
	reader := bufio.NewReader(os.Stdin)

	kmStr, _ := reader.ReadString('\n')
	kmStr = strings.TrimSpace(kmStr)

	km, _ := strconv.ParseFloat(kmStr, 64)

	fmt.Println("Введи время в часах")
	timeStr, _ := reader.ReadString('\n')
	timeStr = strings.TrimSpace(timeStr)

	time, _ := strconv.ParseFloat(timeStr, 64)

	if time == 0 {
		fmt.Println("Время не может быть равно 0")
		return
	}

	results := km / time

	fmt.Println("Твоя скорость в километрах в час —", results)
}


package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("Введи расстояние:")
	reader := bufio.NewReader(os.Stdin)

	kmStr, _ := reader.ReadString('\n')
	kmStr = strings.TrimSpace(kmStr)

	km, _ := strconv.ParseFloat(kmStr, 64)

	fmt.Println("Введи расход топлива машины на 100 км в литрах:")

	fuelStr, _ := reader.ReadString('\n')
	fuelStr = strings.TrimSpace(fuelStr)

	fuel, _ := strconv.ParseFloat(fuelStr, 64)

	fmt.Println("Введи цену за один литр топлива:")
	costStr, _ := reader.ReadString('\n')
	costStr = strings.TrimSpace(costStr)

	cost, _ := strconv.ParseFloat(costStr, 64)

	total := (fuel / 100) * km * cost
	fmt.Println("Поездка обойдется тебе в %.2f рублей", total)
}
*/

package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {

	fmt.Println("Введи первое число:")
	reader := bufio.NewReader(os.Stdin)

	numStr_1, _ := reader.ReadString('\n')
	numStr_1 = strings.TrimSpace(numStr_1)

	num_1, _ := strconv.ParseFloat(numStr_1, 64)

	fmt.Println("Введи второе число:")

	numStr_2, _ := reader.ReadString('\n')
	numStr_2 = strings.TrimSpace(numStr_2)

	num_2, _ := strconv.ParseFloat(numStr_2, 64)

	fmt.Println("Введи операцию, которую хочешь сделать с этими числами: (+, -, *, /)")

	op, _ := reader.ReadString('\n')
	op = strings.TrimSpace(op)

	if op == "+" {
		result := num_1 + num_2
		fmt.Println("Результат:", result)
	} else if op == "-" {
		result := num_1 - num_2
		fmt.Println("Результат:", result)
	} else if op == "/" {
		if num_2 == 0 {
			fmt.Println("Ошибка: деление на ноль невозможно")
			return
		}
		result := num_1 / num_2

		fmt.Println("Результат:", result)
	} else if op == "*" {
		result := num_1 * num_2
		fmt.Println("Результат:", result)
	}
}
